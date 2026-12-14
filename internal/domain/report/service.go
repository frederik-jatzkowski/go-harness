package report

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strings"

	modelentity "github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	modelvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	reportvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/report/value"
)

func (Service) ParseSelection(layer, concepts string, specified bool) (reportvalue.Selection, error) {
	switch layer {
	case "domain", "application":
	default:
		return reportvalue.Selection{}, fmt.Errorf("report layer must be domain or application")
	}
	selection := reportvalue.Selection{Layer: layer}
	if specified {
		for _, concept := range strings.Split(concepts, ",") {
			if !slices.Contains(conceptOrder(layer), concept) {
				return reportvalue.Selection{}, fmt.Errorf("unknown %s report concept %q", layer, concept)
			}
			selection.Concepts = append(selection.Concepts, concept)
		}
	}
	return selection, nil
}

func conceptOrder(layer string) []string {
	if layer == "domain" {
		return []string{"service", "repo", "entity", "value", "config", "unchecked"}
	}
	return []string{"app", "dto", "mapping", "unchecked"}
}

func (Service) Build(architecture modelentity.Architecture, source modelvalue.Source) []reportvalue.Model {
	report := Service{sections: map[string][]reportvalue.Group{}, files: map[string][]modelvalue.File{}, types: map[*types.TypeName]reportvalue.Entry{}}
	for _, file := range source.Files {
		if production(file.Path) {
			report.files[path.Dir(file.Path)] = append(report.files[path.Dir(file.Path)], file)
		}
	}
	report.indexTypes(source)
	var models []reportvalue.Model
	if domain := architecture.Domain(); domain != nil {
		report.domain(*domain)
		models = append(models, report.layer(source, "domain"))
	}
	if application := architecture.Application(); application != nil {
		report.sections = map[string][]reportvalue.Group{}
		report.application(*application)
		models = append(models, report.layer(source, "application"))
	}
	return models
}

func (report Service) layer(source modelvalue.Source, layer string) reportvalue.Model {
	result := reportvalue.Model{Positions: source.Positions, Module: source.Module, Layer: layer}
	for section, groups := range report.sections {
		order := conceptOrder(layer)
		slices.SortFunc(groups, func(a, b reportvalue.Group) int {
			if a.Concept == b.Concept {
				return strings.Compare(a.Directory, b.Directory)
			}
			return slices.Index(order, a.Concept) - slices.Index(order, b.Concept)
		})
		result.Sections = append(result.Sections, reportvalue.Section{Path: section, Groups: groups})
	}
	slices.SortFunc(result.Sections, func(a, b reportvalue.Section) int { return strings.Compare(a.Path, b.Path) })
	return result
}

type Service struct {
	sections        map[string][]reportvalue.Group
	files           map[string][]modelvalue.File
	types           map[*types.TypeName]reportvalue.Entry
	implementations []reportvalue.Implementation
}

func NewService() Service { return Service{} }

func production(file string) bool {
	return strings.HasSuffix(file, ".go") && !strings.HasSuffix(file, "_test.go") && !strings.HasSuffix(file, "_mock.gen.go")
}

func relative(root, dir string) string {
	if root == dir {
		return "."
	}
	return strings.TrimPrefix(dir, root+"/")
}

func (b Service) add(section, concept, directory string, entries []reportvalue.Entry) {
	if len(entries) == 0 {
		return
	}
	slices.SortFunc(entries, compareEntries)
	b.sections[section] = append(b.sections[section], reportvalue.Group{Concept: concept, Directory: directory, Entries: entries})
}

func compareEntries(a, b reportvalue.Entry) int {
	if order := strings.Compare(a.Name, b.Name); order != 0 {
		return order
	}
	return strings.Compare(a.File, b.File)
}

func entryOf(decl modelvalue.Declaration) reportvalue.Entry {
	return reportvalue.Entry{Name: decl.Name, File: decl.File, Line: decl.Position.Line}
}

func (b Service) definition(decl modelvalue.Declaration) reportvalue.Entry {
	entry := entryOf(decl)
	original := decl.Node.(*ast.TypeSpec)
	spec := *original
	doc := spec.Doc
	spec.Doc = nil
	if doc == nil && !decl.Group.Lparen.IsValid() {
		doc = decl.Group.Doc
	}
	entry.Snippet = &ast.GenDecl{Doc: doc, TokPos: decl.Group.TokPos, Tok: token.TYPE, Specs: []ast.Spec{&spec}}
	entry.References = b.references(decl.Type)
	return entry
}

func (b Service) roots(declarations []modelvalue.Declaration, name, packagePath string) []reportvalue.Entry {
	var roots []reportvalue.Entry
	for _, decl := range declarations {
		if _, ok := decl.Node.(*ast.TypeSpec); !ok || decl.Name != name {
			continue
		}
		root := b.definition(decl)
		root.Package = packagePath
		for _, method := range declarations {
			fn, ok := method.Node.(*ast.FuncDecl)
			if !ok || method.Receiver != name || !fn.Name.IsExported() {
				continue
			}
			signature := *fn
			signature.Body = nil
			entry := entryOf(method)
			entry.Snippet = &signature
			entry.References = b.references(method.Type)
			root.Children = append(root.Children, entry)
		}
		slices.SortFunc(root.Children, compareEntries)
		roots = append(roots, root)
	}
	return roots
}

func (b Service) domain(layer modelentity.DomainLayer) {
	for slice := range layer.AllSlices() {
		section := relative(layer.Root(), slice.Path())
		b.sections[section] = nil
		if service := slice.Service(); service != nil {
			b.add(section, "service", "", b.roots(service.Declarations(), "Service", service.Path()))
		}
		var entities, values, configs, repos []reportvalue.Entry
		for _, item := range slice.Entities() {
			entities = append(entities, b.definition(item.Declaration()))
		}
		for _, item := range slice.Values() {
			values = append(values, b.definition(item.Declaration()))
		}
		for _, item := range slice.Configs() {
			configs = append(configs, b.definition(item))
		}
		for _, item := range slice.Repositories() {
			decl := item.Declaration()
			entry := b.definition(decl)
			entry.Children = b.matches(decl.Type)
			repos = append(repos, entry)
		}
		b.add(section, "repo", "", repos)
		b.add(section, "entity", "", entities)
		b.add(section, "value", "", values)
		b.add(section, "config", "", configs)
	}
	b.unchecked(layer.Root(), layer.Unchecked(), func(dir string) string {
		for candidate := path.Dir(dir); candidate != "."; candidate = path.Dir(candidate) {
			if _, ok := b.sections[candidate]; ok {
				return candidate
			}
		}
		return "."
	})
}

func (b Service) application(layer modelentity.ApplicationLayer) {
	for _, app := range layer.Apps() {
		section := relative(layer.Root(), app.Path())
		b.add(section, "app", "", b.roots(app.Declarations(), "App", ""))
		var dtos, mappings []reportvalue.Entry
		for _, item := range app.DTOs() {
			decl := item.Declaration()
			entry := entryOf(decl)
			entry.References = b.references(decl.Type)
			dtos = append(dtos, entry)
		}
		for _, item := range app.Mappings() {
			mappings = append(mappings, entryOf(item.Declaration()))
		}
		b.add(section, "dto", "", dtos)
		b.add(section, "mapping", "", mappings)
	}
	b.unchecked(layer.Root(), layer.Unchecked(), func(dir string) string {
		app, rest, nested := strings.Cut(dir, "/")
		if nested && rest != "" {
			return app
		}
		return "."
	})
}

func (b Service) unchecked(root string, areas []modelentity.Unchecked, sectionFor func(string) string) {
	for _, area := range areas {
		for _, dir := range area.Packages() {
			var entries []reportvalue.Entry
			for _, file := range b.files[dir] {
				entries = append(entries, reportvalue.Entry{Name: path.Base(file.Path), File: file.Path})
			}
			local := relative(root, dir)
			b.add(sectionFor(local), "unchecked", local, entries)
		}
	}
}

// Select projects the completed model. A nil changed set selects a full report.
func (Service) Select(models []reportvalue.Model, selection reportvalue.Selection, changed map[string]bool) (reportvalue.Model, error) {
	for _, model := range models {
		if model.Layer == selection.Layer {
			return selectLayer(model, selection.Concepts, changed), nil
		}
	}
	return reportvalue.Model{}, fmt.Errorf("report layer %q is not configured", selection.Layer)
}

func selectLayer(m reportvalue.Model, concepts []string, changed map[string]bool) reportvalue.Model {
	result := m
	result.Sections = nil
	packages := map[string]bool{}
	for file := range changed {
		if production(file) {
			packages[path.Dir(file)] = true
		}
	}
	for _, section := range m.Sections {
		next := reportvalue.Section{Path: section.Path}
		for _, group := range section.Groups {
			if len(concepts) > 0 && !slices.Contains(concepts, group.Concept) {
				continue
			}
			group.Entries = selectEntries(group.Entries, changed, packages)
			if len(group.Entries) > 0 {
				next.Groups = append(next.Groups, group)
			}
		}
		if len(next.Groups) > 0 {
			result.Sections = append(result.Sections, next)
		}
	}
	return result
}

func selectEntries(entries []reportvalue.Entry, changed, packages map[string]bool) []reportvalue.Entry {
	if changed == nil {
		return entries
	}
	var result []reportvalue.Entry
	for _, entry := range entries {
		entry.Children = selectEntries(entry.Children, changed, packages)
		entry.Modified = changed[entry.File] || packages[entry.Package]
		if !entry.Modified && len(entry.Children) == 0 {
			continue
		}
		if !changed[entry.File] {
			entry.Snippet = nil
		}
		result = append(result, entry)
	}
	return result
}
