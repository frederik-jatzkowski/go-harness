package appentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/application/app/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/shared"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/ast"
	"go/build/constraint"
	"go/token"
	"path"
	"regexp"
	"strings"
)

type Rule struct{ config appvalue.Config }

func NewRule(config appvalue.Config) Rule { return Rule{config: config} }
func (r Rule) Check(app modelentity.App, architecture modelentity.Architecture) []modelvalue.Diagnostic {
	var diagnostics []modelvalue.Diagnostic
	filename := regexp.MustCompile("^app(_[a-z]+)*\\.go$")
	for _, file := range app.Files() {
		base := path.Base(file.Path)
		pos := token.Position{Filename: file.Path}
		if !filename.MatchString(base) {
			diagnostics = append(diagnostics, modelvalue.Diagnostic{Position: pos, Rule: "app-filename", Message: "use app.go or app_<use_case>.go"})
		} else if r.config.RequireUseCaseNameInExportedMethods && base != "app.go" && !strings.HasSuffix(base, "_test.go") {
			diagnostics = append(diagnostics, useCase(file, app.Declarations())...)
		}
	}
	typesFound, constructors := 0, 0
	for _, d := range app.Declarations() {
		if r.config.RequireDomainInputValidation {
			diagnostics = append(diagnostics, checkInputs(d, architecture)...)
		}
		valid := false
		switch node := d.Node.(type) {
		case *ast.TypeSpec:
			valid = shared.NewService().NamedStruct(node, "App")
			if valid {
				typesFound++
			}
		case *ast.FuncDecl:
			if node.Recv != nil {
				valid = d.Receiver == "App"
			} else {
				valid = d.Name == "NewApp" && shared.NewService().Constructor(node, "App", r.config.AllowConstructorError)
				if valid {
					constructors++
				}
			}
		}
		if !valid {
			diagnostics = append(diagnostics, shared.NewService().Finding(d, "app", "use App, a NewApp value constructor, or an App method"))
		}
	}
	if typesFound != 1 || constructors != 1 {
		diagnostics = append(diagnostics, modelvalue.Diagnostic{Position: token.Position{Filename: app.Path()}, Rule: "app", Message: "define exactly one App and one NewApp value constructor"})
	}
	return diagnostics
}
func useCase(file modelvalue.File, entries []modelvalue.Declaration) []modelvalue.Diagnostic {
	name := strings.TrimSuffix(strings.TrimPrefix(path.Base(file.Path), "app_"), ".go")
	required := useCaseName(name)
	variant := required
	if split := strings.LastIndexByte(name, '_'); split >= 0 && hasBuildConstraint(file.AST) {
		variant = useCaseName(name[:split])
	}
	var diagnostics []modelvalue.Diagnostic
	count := 0
	for _, d := range entries {
		if d.File == file.Path && d.Receiver != "" && ast.IsExported(d.Name) {
			count++
			if !strings.Contains(d.Name, required) && !strings.Contains(d.Name, variant) {
				diagnostics = append(diagnostics, shared.NewService().Finding(d, "app-use-case", "exported method name must include "+variant))
			}
		}
	}
	if count == 0 {
		diagnostics = append(diagnostics, modelvalue.Diagnostic{Position: token.Position{Filename: file.Path}, Rule: "app-use-case", Message: "declare an exported use-case method"})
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
