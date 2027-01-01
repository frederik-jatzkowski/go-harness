package harness_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Prevents a changed method from duplicating its unchanged type definition,
// and a changed implementation from duplicating its unchanged repository contract.
func TestReportWorkingTree(t *testing.T) {
	const service = "internal/domain/zeta/service.go"
	const method = "internal/domain/zeta/service_read.go"
	const app = "internal/application/read/app.go"
	const appMethod = "internal/application/read/app_read.go"
	const unchecked = "internal/domain/zeta/notes/two.go"
	const implementation = "internal/infrastructure/store/store.go"
	const value = "internal/domain/alpha/value/id.go"
	root := fixture(t, map[string]string{
		"go.mod":          "module example.com/report\n\ngo 1.27.1\n",
		"go-harness.yaml": "plugins:\n  domain:\n    path: internal/domain\n    unchecked: [zeta/notes/**, zeta/data/**]\n  application:\n    path: internal/application\nunchecked: [internal/infrastructure/**]\n",
		service:           "package zeta\ntype Service struct{}\nfunc (Service) Save() {}",
		method:            "package zeta\nfunc (Service) Read() int { return 1 }",
		app:               "package read\ntype App struct{}\nfunc (App) Save() {}",
		appMethod:         "package read\nfunc (App) Read() int { return 1 }",
		value:             "package alphavalue\ntype ID int",
		"internal/domain/zeta/repository/store.go": "package zetarepository\ntype Store interface{ Read() int }",
		"internal/domain/zeta/notes/one.go":        "package notes\nconst One = 1",
		unchecked:                                  "package notes\nconst Two = 2",
		"internal/domain/zeta/data/item.go":        "package data\nconst Item = 1",
		implementation:                             "package store\ntype store struct{}\nfunc (*store) Read() int { return 1 }",
	})
	render := func(args ...string) string {
		t.Helper()
		var output, diagnostics bytes.Buffer
		command := append([]string{"report", "--root", root}, args...)
		if code := runDefault(command, &output, &diagnostics); code != 0 {
			t.Fatalf("report exit %d: %s", code, &diagnostics)
		}
		return output.String()
	}
	full := render("domain")
	if !strings.Contains(full, "type Service struct") || strings.Index(full, "## alpha") < 0 ||
		strings.Index(full, "## alpha") >= strings.Index(full, "## zeta") ||
		strings.Count(full, "### unchecked") != 2 || !strings.Contains(full, "one.go") {
		t.Fatalf("unexpected full report:\n%s", full)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}
	git("init", "-q")
	git("add", ".")
	git("-c", "user.name=Harness Test", "-c", "user.email=harness@example.test", "commit", "-qm", "base")
	trace := filepath.Join(t.TempDir(), "git-trace")
	t.Setenv("GIT_TRACE", trace)
	render("domain")
	if _, err := os.Stat(trace); !os.IsNotExist(err) {
		t.Fatalf("full report invoked Git: trace stat returned %v", err)
	}
	t.Setenv("GIT_TRACE", "")
	if empty := render("domain", "--diff"); strings.Contains(empty, "\n## ") {
		t.Fatalf("empty diff has entries:\n%s", empty)
	}
	for _, name := range []string{method, appMethod, unchecked, implementation} {
		file := filepath.Join(root, name)
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, append(source, []byte("\n// changed\n")...), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(root, value)); err != nil {
		t.Fatal(err)
	}
	git("add", method, unchecked)
	const added = "internal/domain/zeta/data/new.go"
	if err := os.WriteFile(filepath.Join(root, added), []byte("package data\nconst New = 2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "--intent-to-add", added)
	domain := render("domain", "--diff")
	for _, want := range []string{"func (Service) Read()", "two.go", "new.go", "*internal/infrastructure/store/store", "[`Store`]"} {
		if !strings.Contains(domain, want) {
			t.Fatalf("missing %q:\n%s", want, domain)
		}
	}
	for _, excluded := range []string{"type Service struct", "func (Service) Save", "one.go", "type Store interface", "## alpha"} {
		if strings.Contains(domain, excluded) {
			t.Fatalf("unexpected %q:\n%s", excluded, domain)
		}
	}
	application := render("application", "--diff")
	if !strings.Contains(application, "func (App) Read()") || strings.Contains(application, "type App struct") {
		t.Fatalf("unexpected application diff:\n%s", application)
	}
	if filtered := render("domain", "--diff", "--concepts=unchecked"); strings.Contains(filtered, "### service") {
		t.Fatalf("unexpected service subsection:\n%s", filtered)
	}
	if err := os.WriteFile(filepath.Join(root, service), []byte("package zeta\ntype Service struct{ count int }"), 0600); err != nil {
		t.Fatal(err)
	}
	if changedType := render("domain", "--diff", "--concepts=service"); !strings.Contains(changedType, "type Service struct") {
		t.Fatalf("changed type has no definition:\n%s", changedType)
	}
	var output, diagnostics bytes.Buffer
	if code := runDefault([]string{"report", "domain", "--root", root, "--diff", "--base=missing"}, &output, &diagnostics); code == 0 || !strings.Contains(diagnostics.String(), "git diff against missing") {
		t.Fatalf("invalid comparison base: exit %d, %s", code, &diagnostics)
	}
}

// Prevents invalid report selections from reaching source loading.
func TestReportSelection(t *testing.T) {
	t.Parallel()
	root := fixture(t, map[string]string{
		"go.mod":                        "module example.com/report\n\ngo 1.27.1\n",
		"go-harness.yaml":               "plugins:\n  application:\n    path: internal/application\n  enums: {}\n",
		"internal/application/a/app.go": "invalid Go source",
	})
	for _, tc := range []struct {
		args []string
		want string
	}{
		// Rejects a missing plugin.
		{nil, "accepts 1 arg"},
		// Rejects a plugin that the configuration does not enable.
		{[]string{"domain"}, `plugin "domain" is not enabled`},
		// Rejects a plugin without a report.
		{[]string{"enums"}, `plugin "enums" does not provide a report`},
		// Rejects concepts owned by another plugin.
		{[]string{"application", "--concepts=repo"}, `unknown application report concept "repo"`},
		// Rejects an explicitly empty concept list.
		{[]string{"application", "--concepts="}, `unknown application report concept ""`},
		// Rejects a Git comparison argument in full mode.
		{[]string{"application", "--base=HEAD"}, "--base requires --diff"},
	} {
		var output, diagnostics bytes.Buffer
		if code := runDefault(append([]string{"report", "--root", root}, tc.args...), &output, &diagnostics); code != 2 || !strings.Contains(diagnostics.String(), tc.want) {
			t.Fatalf("%v: exit %d, %s", tc.args, code, &diagnostics)
		}
	}
}
