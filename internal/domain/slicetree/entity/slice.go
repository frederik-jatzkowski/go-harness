package slicetreeentity

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"strings"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Slice is a package with one main type, its supporting packages, and its
// children.
type Slice struct {
	path         string
	pkg          plugin.Package
	positions    *token.FileSet
	declarations []plugin.Declaration
	roles        []Role
	children     []plugin.Package
}

func NewSlice(path string, pkg plugin.Package, positions *token.FileSet, declarations []plugin.Declaration, roles []Role, children []plugin.Package) Slice {
	return Slice{path: path, pkg: pkg, positions: positions, declarations: declarations, roles: roles, children: children}
}

// Path is relative to the root of the tree.
func (e Slice) Path() string                       { return e.path }
func (e Slice) Package() plugin.Package            { return e.pkg }
func (e Slice) Declarations() []plugin.Declaration { return e.declarations }
func (e Slice) Roles() []Role                      { return e.roles }
func (e Slice) Children() []plugin.Package         { return e.children }

// Segments splits the path. The root has no segments.
func (e Slice) Segments() []string {
	if e.path == "." {
		return nil
	}
	return strings.Split(e.path, "/")
}

// Operations returns the files named after an operation, such as handler_get.go
// for the main file handler.go.
func (e Slice) Operations(main string) []Operation {
	var operations []Operation
	for _, file := range e.pkg.Files {
		name, ok := strings.CutPrefix(strings.TrimSuffix(path.Base(file.Path), ".go"), main+"_")
		if !ok || !file.Production() {
			continue
		}
		var declarations []plugin.Declaration
		for _, declaration := range e.declarations {
			if declaration.File == file.Path {
				declarations = append(declarations, declaration)
			}
		}
		operations = append(operations, NewOperation(name, file, declarations))
	}
	return operations
}

// Finding returns a finding at a node of the slice's source.
func (e Slice) Finding(node ast.Node, rule, message string) plugin.Finding {
	return plugin.Finding{Position: e.positions.Position(node.Pos()), Rule: rule, Message: message}
}

// Inspect visits every node in the slice's function bodies.
func (e Slice) Inspect(visit func(declaration plugin.Declaration, info *types.Info, node ast.Node)) {
	for _, declaration := range e.declarations {
		function := declaration.Function
		if function.Syntax == nil || function.Syntax.Body == nil {
			continue
		}
		ast.Inspect(function.Syntax.Body, func(node ast.Node) bool {
			if node != nil {
				visit(declaration, function.Info, node)
			}
			return true
		})
	}
}

// References returns the package-level functions and methods named name that the
// slice's function bodies mention, by the import path of their package.
func (e Slice) References(name string) map[string]bool {
	found := map[string]bool{}
	e.Inspect(func(_ plugin.Declaration, info *types.Info, node ast.Node) {
		if id, ok := node.(*ast.Ident); ok && id.Name == name {
			if function, ok := info.Uses[id].(*types.Func); ok && function.Pkg() != nil {
				found[function.Pkg().Path()] = true
			}
		}
	})
	return found
}
