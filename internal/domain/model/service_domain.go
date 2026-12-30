package model

import (
	"fmt"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/ast"
	"maps"
	"path"
	"slices"
	"strings"
)

func domainLayer(source modelvalue.Source, layout modelvalue.Layout, groups map[string][]modelvalue.File, docs map[string]string, index map[string]modelentity.Entity) (modelentity.DomainLayer, []modelvalue.Diagnostic) {
	domain := layout.Domain
	var packages []modelentity.Package
	var diagnostics []modelvalue.Diagnostic
	areas := map[string][]string{}
	slicePaths := map[string]bool{}
	for _, dir := range source.Directories {
		if dir == domain.Path || !inside(domain.Path, dir) || uncheckedSelector(layout.Unchecked, dir) != "" {
			continue
		}
		local := relative(domain.Path, dir)
		if uncheckedSelector(domain.Unchecked, local) != "" {
			continue
		}
		slicePath, role, valid := domainRole(local, layout.MaxDomainDepth)
		if valid && role == "service" {
			slicePaths[slicePath] = true
		}
	}
	services := map[string]modelentity.Service{}
	entities := map[string][]modelentity.Entity{}
	values := map[string][]modelentity.Value{}
	configs := map[string][]modelvalue.Declaration{}
	repositories := map[string][]modelentity.Repository{}
	for _, dir := range slices.Sorted(maps.Keys(groups)) {
		files := groups[dir]
		local := relative(domain.Path, dir)
		if selector := uncheckedSelector(domain.Unchecked, local); selector != "" {
			areas[selector] = append(areas[selector], dir)
			continue
		}
		slicePath, role, valid := domainRole(local, layout.MaxDomainDepth)
		if !valid {
			message := "invalid domain slice or role package placement"
			if slicePath != "" {
				message = fmt.Sprintf("domain slice exceeds max_domain_depth of %d", layout.MaxDomainDepth)
			}
			diagnostics = append(diagnostics, diagnostic(source.Positions.Position(files[0].AST.Package), "domain-layout", message))
			continue
		}
		for parent := slicePath; parent != "."; parent = path.Dir(parent) {
			slicePaths[parent] = true
		}
		slicePaths[slicePath] = true
		name := path.Base(path.Join(domain.Path, slicePath))
		if role != "service" {
			if layout.DomainPrefixedPackages {
				name += role
			} else {
				name = role
			}
		}
		diagnostics = append(diagnostics, packageNames(source, files, name)...)
		entries, findings := declarations(source, files, role, docs)
		diagnostics = append(diagnostics, findings...)
		if role == "config" {
			for _, entry := range entries {
				if spec, ok := entry.Node.(*ast.TypeSpec); ok && !spec.Assign.IsValid() {
					if _, ok := spec.Type.(*ast.StructType); ok {
						configs[slicePath] = append(configs[slicePath], entry)
						continue
					}
				}
				diagnostics = append(diagnostics, diagnostic(entry.Position, "recognition", "config packages only allow named struct definitions"))
			}
		} else if role == "service" {
			services[slicePath] = modelentity.NewService(dir, entries, files)
		} else {
			names := map[string]bool{}
			for _, entry := range entries {
				if _, ok := entry.Node.(*ast.TypeSpec); ok {
					names[entry.Name] = true
				}
			}
			for _, entry := range entries {
				switch node := entry.Node.(type) {
				case *ast.TypeSpec:
					switch role {
					case "entity":
						doc := node.Doc
						if doc == nil && !entry.Group.Lparen.IsValid() {
							doc = entry.Group.Doc
						}
						entity := modelentity.NewEntity(entry, len(rootDirectives(doc)) == 1)
						entities[slicePath] = append(entities[slicePath], entity)
						if !node.Assign.IsValid() {
							index[qualified(entry)] = entity
						}
					case "value":
						values[slicePath] = append(values[slicePath], modelentity.NewValue(entry))
					case "repository":
						repositories[slicePath] = append(repositories[slicePath], modelentity.NewRepository(entry))
					}
				case *ast.FuncDecl:
					if role != "repository" && (node.Recv == nil || names[entry.Receiver]) {
						continue
					}
					diagnostics = append(diagnostics, diagnostic(entry.Position, "recognition", "function has no approved role in the "+role+" package"))
				default:
					if entry.Enum {
						continue
					}
					diagnostics = append(diagnostics, diagnostic(entry.Position, "recognition", "declaration has no architectural concept in the "+role+" package"))
				}
			}
		}
		packages = append(packages, modelentity.NewPackage(dir, packagePath(source.Module, dir), role, entries))
	}
	children := map[string][]modelentity.DomainSlice{}
	var roots []modelentity.DomainSlice
	paths := slices.Sorted(maps.Keys(slicePaths))
	for _, slicePath := range slices.Backward(paths) {
		descendants := children[slicePath]
		slices.Reverse(descendants)
		var service *modelentity.Service
		if item, ok := services[slicePath]; ok {
			service = &item
		}
		slice := modelentity.NewDomainSlice(slicePath, service, entities[slicePath], values[slicePath], configs[slicePath], repositories[slicePath], descendants, source.Readmes[path.Join(domain.Path, slicePath)])
		switch {
		case slicePath == "." || path.Dir(slicePath) == ".":
			roots = append(roots, slice)
		default:
			parent := path.Dir(slicePath)
			children[parent] = append(children[parent], slice)
		}
	}
	slices.Reverse(roots)
	return modelentity.NewDomainLayer(domain.Path, packages, roots, uncheckedAreas(domain.Unchecked, areas)), diagnostics
}

func domainRole(dir string, maxDepth int) (string, string, bool) {
	if dir == "." {
		return ".", "service", true
	}
	parts := strings.Split(dir, "/")
	role := "service"
	for i, part := range parts {
		switch part {
		case "entity", "value", "repository", "config", "settings":
			if part == "settings" {
				return "", "", false
			}
			if i == 0 || i != len(parts)-1 {
				return "", "", false
			}
			role = part
		}
	}
	if role != "service" {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, "/"), role, maxDepth == 0 || len(parts) <= maxDepth
}

func packageNames(source modelvalue.Source, files []modelvalue.File, name string) []modelvalue.Diagnostic {
	var diagnostics []modelvalue.Diagnostic
	for _, file := range files {
		actual := file.AST.Name.Name
		if actual != name && !(strings.HasSuffix(file.Path, "_test.go") && actual == name+"_test") {
			diagnostics = append(diagnostics, diagnostic(source.Positions.Position(file.AST.Name.Pos()), "package-name", "use package "+name))
		}
	}
	return diagnostics
}
