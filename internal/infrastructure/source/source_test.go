package source

import (
	"go/ast"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

func parse(t *testing.T, files map[string]string) *plugin.Program {
	t.Helper()
	t.Setenv("GOWORK", "off")
	root := t.TempDir()
	for name, body := range files {
		target := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	program, err := Parse(root, "", false)
	if err != nil {
		t.Fatal(err)
	}
	return program
}

// Prevents the type checker from parsing files again, which would also detach
// type information from the syntax that plugins see.
func TestParseOnce(t *testing.T) {
	program := parse(t, map[string]string{
		"go.mod":      "module example.com/once\n\ngo 1.27.1\n",
		"a/a.go":      "package a\n\nimport \"example.com/once/b\"\n\nfunc A() int { return b.B() }\n",
		"a/a_test.go": "package a\n\nfunc helper() {}\n",
		"b/b.go":      "package b\n\nfunc B() int { return 1 }\n",
	})
	seen := map[string]int{}
	for file := range program.Positions.Iterate {
		seen[filepath.Base(file.Name())]++
	}
	for _, name := range []string{"a.go", "a_test.go", "b.go"} {
		if seen[name] != 1 {
			t.Errorf("%s was parsed %d times", name, seen[name])
		}
	}
	for _, pkg := range program.Packages {
		for _, declaration := range program.Declarations(pkg.Files...) {
			typed := declaration.Function.Syntax == declaration.Node && declaration.Type != nil
			if test := declaration.Name == "helper"; typed == test {
				t.Errorf("%s: typed %t", declaration.Name, typed)
			}
		}
	}
}

// Prevents files that import "C" from losing their type information, because the
// type checker sees a translated copy of them.
func TestCgo(t *testing.T) {
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("requires gcc")
	}
	t.Setenv("CGO_ENABLED", "1")
	program := parse(t, map[string]string{
		"go.mod": "module example.com/native\n\ngo 1.27.1\n",
		"n/n.go": "package n\n\n// int one(void) { return 1; }\nimport \"C\"\n\ntype Number int\n\nfunc One() Number { return Number(C.one()) }\n",
	})
	checked := 0
	for _, declaration := range program.Declarations(program.Packages[0].Files...) {
		checked++
		if declaration.Type == nil {
			t.Errorf("%s has no type", declaration.Name)
		}
		if _, ok := declaration.Node.(*ast.FuncDecl); ok && (declaration.Function.Info == nil || declaration.Position.Filename == "" || declaration.Node.Pos() == token.NoPos) {
			t.Errorf("%s has no function information", declaration.Name)
		}
	}
	if checked != 2 {
		t.Errorf("found %d declarations", checked)
	}
}

// Prevents go-harness and the Go command from disagreeing about the packages of
// a module with ignore directives.
func TestIgnoreDirectives(t *testing.T) {
	program := parse(t, map[string]string{
		"go.mod":                       "module example.com/web\n\ngo 1.27.1\n\nignore (\n\t./web/generated\n\tnode_modules\n)\n",
		"web/web.go":                   "package web\n",
		"web/generated/broken.go":      "package broken\n\nfunc {",
		"web/generated2/ok.go":         "package generated2\n",
		"api/web/generated/ok.go":      "package generated\n",
		"web/node_modules/x/broken.go": "package broken\n\nfunc {",
	})
	var got []string
	for _, pkg := range program.Packages {
		got = append(got, pkg.Dir)
	}
	if want := []string{"api/web/generated", "web/generated2", "web"}; !slices.Equal(got, want) {
		t.Errorf("got packages %q, want %q", got, want)
	}
}
