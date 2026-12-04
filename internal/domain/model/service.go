package model

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/ast"
	"go/token"
	"path"
	"strings"
)

type Service struct{}

func NewService() Service { return Service{} }

func (Service) Build(source modelvalue.Source, layout modelvalue.Layout) (modelentity.Architecture, []modelvalue.Diagnostic) {
	enums, enumDeclarations := discoverEnums(source, layout)
	source.EnumDeclarations = enumDeclarations
	docs := make(map[string]string)
	for _, file := range source.Files {
		for node := range ast.Preorder(file.AST) {
			switch item := node.(type) {
			case *ast.FuncDecl:
				docs[source.Positions.Position(item.Name.Pos()).String()] = strings.TrimSpace(item.Doc.Text())
			case *ast.InterfaceType:
				for _, field := range item.Methods.List {
					for _, name := range field.Names {
						docs[source.Positions.Position(name.Pos()).String()] = strings.TrimSpace(field.Doc.Text())
					}
				}
			}
		}
	}
	areaPaths := make(map[string][]string)
	groups := make(map[string][]modelvalue.File)
	var dirs []string
	var diagnostics []modelvalue.Diagnostic
	for _, file := range source.Files {
		dir := path.Dir(file.Path)
		if _, seen := groups[dir]; !seen {
			dirs = append(dirs, dir)
		}
		groups[dir] = append(groups[dir], file)
	}
	domainFiles := make(map[string][]modelvalue.File)
	appFiles := make(map[string][]modelvalue.File)
	for _, dir := range dirs {
		files := groups[dir]
		if selector := uncheckedSelector(layout.Unchecked, dir); selector != "" {
			areaPaths[selector] = append(areaPaths[selector], dir)
			continue
		}
		domainMatch := layout.Domain != nil && inside(layout.Domain.Path, dir)
		applicationMatch := layout.Application != nil && inside(layout.Application.Path, dir)
		switch {
		case domainMatch && applicationMatch:
			diagnostics = append(diagnostics, diagnostic(source.Positions.Position(files[0].AST.Package), "recognition", "package matches both domain and application layers"))
		case domainMatch:
			domainFiles[dir] = files
		case applicationMatch:
			appFiles[dir] = files
		default:
			diagnostics = append(diagnostics, diagnostic(source.Positions.Position(files[0].AST.Package), "recognition", "package needs a configured layer or an explicit unchecked path"))
		}
	}
	entities := make(map[string]modelentity.Entity)
	var domain *modelentity.DomainLayer
	var application *modelentity.ApplicationLayer
	if layout.Domain != nil {
		layer, findings := domainLayer(source, layout, domainFiles, docs, entities)
		domain, diagnostics = &layer, append(diagnostics, findings...)
	}
	if layout.Application != nil {
		layer, findings := applicationLayer(source, *layout.Application, appFiles, docs)
		application, diagnostics = &layer, append(diagnostics, findings...)
	}
	return modelentity.NewArchitecture(source.Module, domain, application, uncheckedAreas(layout.Unchecked, areaPaths), entities, enums), diagnostics
}

func diagnostic(position token.Position, rule, message string) modelvalue.Diagnostic {
	return modelvalue.Diagnostic{Position: position, Rule: rule, Message: message}
}

func inside(root, dir string) bool { return root == dir || strings.HasPrefix(dir, root+"/") }
func relative(root, dir string) string {
	if root == dir {
		return "."
	}
	return strings.TrimPrefix(dir, root+"/")
}

func uncheckedSelector(selectors []string, dir string) string {
	for _, selector := range selectors {
		if matchPath(strings.Split(selector, "/"), strings.Split(dir, "/")) {
			return selector
		}
	}
	return ""
}

func matchPath(pattern, dir []string) bool {
	if len(pattern) == 0 {
		return len(dir) == 0
	}
	if pattern[0] == "**" {
		return matchPath(pattern[1:], dir) || len(dir) > 0 && matchPath(pattern, dir[1:])
	}
	return len(dir) > 0 && pattern[0] == dir[0] && matchPath(pattern[1:], dir[1:])
}

func uncheckedAreas(selectors []string, paths map[string][]string) []modelentity.Unchecked {
	var areas []modelentity.Unchecked
	for _, selector := range selectors {
		areas = append(areas, modelentity.NewUnchecked(selector, paths[selector]))
	}
	return areas
}
