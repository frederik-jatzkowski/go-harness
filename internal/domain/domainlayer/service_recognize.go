package domainlayer

import (
	"fmt"
	"go/ast"
	"maps"
	"path"
	"slices"
	"strings"

	domainlayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/entity"
	domainlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Recognize assigns a role to every checked package and declaration.
func (Service) Recognize(pass *plugin.Pass, options domainlayervalue.Options) (domainlayerentity.DomainLayer, []plugin.Finding) {
	source, syntax := pass.Program, program.NewService()
	var packages []domainlayerentity.Package
	var diagnostics []plugin.Finding
	slicePaths := map[string]bool{}
	for _, dir := range pass.Directories() {
		if dir == options.Path {
			continue
		}
		slicePath, role, valid := domainRole(syntax.Relative(options.Path, dir), options.MaxDomainDepth)
		if valid && role == "service" {
			slicePaths[slicePath] = true
		}
	}
	services := map[string]domainlayerentity.Service{}
	entities := map[string][]domainlayerentity.Entity{}
	values := map[string][]domainlayerentity.Value{}
	configs := map[string][]plugin.Declaration{}
	repositories := map[string][]domainlayerentity.Repository{}
	for _, pkg := range pass.Packages() {
		files := pkg.Files
		slicePath, role, valid := domainRole(syntax.Relative(options.Path, pkg.Dir), options.MaxDomainDepth)
		if !valid {
			message := "invalid domain slice or role package placement"
			if slicePath != "" {
				message = fmt.Sprintf("domain slice exceeds max_domain_depth of %d", options.MaxDomainDepth)
			}
			diagnostics = append(diagnostics, plugin.Finding{Position: source.Positions.Position(files[0].AST.Package), Rule: "domain-layout", Message: message})
			continue
		}
		for parent := slicePath; parent != "."; parent = path.Dir(parent) {
			slicePaths[parent] = true
		}
		slicePaths[slicePath] = true
		name := path.Base(path.Join(options.Path, slicePath))
		if role != "service" {
			if options.DomainPrefixedPackages {
				name += role
			} else {
				name = role
			}
		}
		diagnostics = append(diagnostics, syntax.PackageNames(source, files, name)...)
		entries, findings := syntax.Declarations(source, files, role)
		diagnostics = append(diagnostics, findings...)
		if role == "config" {
			for _, entry := range entries {
				if spec, ok := entry.Node.(*ast.TypeSpec); ok && !spec.Assign.IsValid() {
					if _, ok := spec.Type.(*ast.StructType); ok {
						configs[slicePath] = append(configs[slicePath], entry)
						continue
					}
				}
				diagnostics = append(diagnostics, entry.Finding("recognition", "config packages only allow named struct definitions"))
			}
		} else if role == "service" {
			services[slicePath] = domainlayerentity.NewService(pkg.Dir, entries, files)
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
						entities[slicePath] = append(entities[slicePath], domainlayerentity.NewEntity(entry, syntax.IsRoot(entry)))
					case "value":
						values[slicePath] = append(values[slicePath], domainlayerentity.NewValue(entry))
					case "repository":
						repositories[slicePath] = append(repositories[slicePath], domainlayerentity.NewRepository(entry))
					}
				case *ast.FuncDecl:
					if role != "repository" && (node.Recv == nil || names[entry.Receiver]) {
						continue
					}
					diagnostics = append(diagnostics, entry.Finding("recognition", "function has no approved role in the "+role+" package"))
				default:
					if entry.Enum {
						continue
					}
					diagnostics = append(diagnostics, entry.Finding("recognition", "declaration has no architectural concept in the "+role+" package"))
				}
			}
		}
		packages = append(packages, domainlayerentity.NewPackage(pkg.Dir, pkg.ImportPath, role, entries))
	}
	children := map[string][]domainlayerentity.DomainSlice{}
	var roots []domainlayerentity.DomainSlice
	paths := slices.Sorted(maps.Keys(slicePaths))
	for _, slicePath := range slices.Backward(paths) {
		descendants := children[slicePath]
		slices.Reverse(descendants)
		var service *domainlayerentity.Service
		if item, ok := services[slicePath]; ok {
			service = &item
		}
		slice := domainlayerentity.NewDomainSlice(slicePath, service, entities[slicePath], values[slicePath], configs[slicePath], repositories[slicePath], descendants, source.Readmes[path.Join(options.Path, slicePath)])
		switch {
		case slicePath == "." || path.Dir(slicePath) == ".":
			roots = append(roots, slice)
		default:
			parent := path.Dir(slicePath)
			children[parent] = append(children[parent], slice)
		}
	}
	slices.Reverse(roots)
	return domainlayerentity.NewDomainLayer(source.Module, options.Path, packages, roots, pass.UncheckedPackages()), diagnostics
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
