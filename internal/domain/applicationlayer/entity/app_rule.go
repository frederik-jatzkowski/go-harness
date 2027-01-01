package applicationlayerentity

import (
	"go/ast"
	"go/build/constraint"
	"go/token"
	"go/types"
	"path"
	"regexp"
	"strings"

	applicationlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/applicationlayer/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type AppRule struct {
	config applicationlayervalue.AppOptions
}

func NewAppRule(config applicationlayervalue.AppOptions) AppRule { return AppRule{config: config} }
func (r AppRule) Check(app App, isDomainValue func(types.Type) bool) []plugin.Finding {
	var diagnostics []plugin.Finding
	filename := regexp.MustCompile("^app(_[a-z]+)*\\.go$")
	for _, file := range app.Files() {
		base := path.Base(file.Path)
		pos := token.Position{Filename: file.Path}
		if !filename.MatchString(base) {
			diagnostics = append(diagnostics, plugin.Finding{Position: pos, Rule: "app-filename", Message: "use app.go or app_<use_case>.go"})
		} else if r.config.RequireUseCaseNameInExportedMethods && base != "app.go" && !strings.HasSuffix(base, "_test.go") {
			diagnostics = append(diagnostics, useCase(file, app.Declarations())...)
		}
	}
	typesFound, constructors := 0, 0
	for _, d := range app.Declarations() {
		if r.config.RequireDomainInputValidation {
			diagnostics = append(diagnostics, checkInputs(d, isDomainValue)...)
		}
		valid := false
		switch node := d.Node.(type) {
		case *ast.TypeSpec:
			valid = program.NewService().NamedStruct(node, "App")
			if valid {
				typesFound++
			}
		case *ast.FuncDecl:
			if node.Recv != nil {
				valid = d.Receiver == "App"
			} else {
				valid = d.Name == "NewApp" && program.NewService().Constructor(node, "App", r.config.AllowConstructorError)
				if valid {
					constructors++
				}
			}
		}
		if !valid {
			diagnostics = append(diagnostics, d.Finding("app", "use App, a NewApp value constructor, or an App method"))
		}
	}
	if typesFound != 1 || constructors != 1 {
		diagnostics = append(diagnostics, plugin.Finding{Position: token.Position{Filename: app.Path()}, Rule: "app", Message: "define exactly one App and one NewApp value constructor"})
	}
	return diagnostics
}
func useCase(file plugin.File, entries []plugin.Declaration) []plugin.Finding {
	name := strings.TrimSuffix(strings.TrimPrefix(path.Base(file.Path), "app_"), ".go")
	required := useCaseName(name)
	variant := required
	if split := strings.LastIndexByte(name, '_'); split >= 0 && hasBuildConstraint(file.AST) {
		variant = useCaseName(name[:split])
	}
	var diagnostics []plugin.Finding
	count := 0
	for _, d := range entries {
		if d.File == file.Path && d.Receiver != "" && ast.IsExported(d.Name) {
			count++
			if !strings.Contains(d.Name, required) && !strings.Contains(d.Name, variant) {
				diagnostics = append(diagnostics, d.Finding("app-use-case", "exported method name must include "+variant))
			}
		}
	}
	if count == 0 {
		diagnostics = append(diagnostics, plugin.Finding{Position: token.Position{Filename: file.Path}, Rule: "app-use-case", Message: "declare an exported use-case method"})
	}
	return diagnostics
}

func hasBuildConstraint(file *ast.File) bool {
	if file == nil {
		return false
	}
	for _, group := range file.Comments {
		if group.End() > file.Package {
			break
		}
		for _, comment := range group.List {
			if constraint.IsGoBuild(comment.Text) || constraint.IsPlusBuild(comment.Text) {
				return true
			}
		}
	}
	return false
}

func useCaseName(name string) string {
	words := strings.Split(name, "_")
	for i, word := range words {
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, "")
}
