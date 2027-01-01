package program

import (
	"go/ast"
	"path"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// OperationEntries reports the type with the given name and its exported methods.
func (Service) OperationEntries(declarations []plugin.Declaration, name, packagePath string) []plugin.Entry {
	var entries []plugin.Entry
	for _, declaration := range declarations {
		if _, ok := declaration.Node.(*ast.TypeSpec); !ok || declaration.Name != name {
			continue
		}
		entry := declaration.Snippet()
		entry.Package = packagePath
		for _, method := range declarations {
			if function, ok := method.Node.(*ast.FuncDecl); ok && method.Receiver == name && function.Name.IsExported() {
				entry.Children = append(entry.Children, method.Snippet())
			}
		}
		entries = append(entries, entry)
	}
	return entries
}

// FileEntries links to the production files of a package.
func (Service) FileEntries(pkg plugin.Package) []plugin.Entry {
	var entries []plugin.Entry
	for _, file := range pkg.Files {
		if file.Production() {
			entries = append(entries, plugin.Entry{Name: path.Base(file.Path), File: file.Path})
		}
	}
	return entries
}
