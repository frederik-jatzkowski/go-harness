package modelentity

import (
	"go/ast"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
)

type Package struct {
	path, importPath, role string
	declarations           []modelvalue.Declaration
}

func NewPackage(path, importPath, role string, declarations []modelvalue.Declaration) Package {
	return Package{path, importPath, role, declarations}
}
func (p Package) Path() string                           { return p.path }
func (p Package) ImportPath() string                     { return p.importPath }
func (p Package) Role() string                           { return p.role }
func (p Package) Declarations() []modelvalue.Declaration { return p.declarations }
func (p Package) Functions() []modelvalue.Declaration {
	if p.role != "entity" && p.role != "value" {
		return nil
	}
	var functions []modelvalue.Declaration
	for _, declaration := range p.declarations {
		if function, ok := declaration.Node.(*ast.FuncDecl); ok && function.Recv == nil {
			functions = append(functions, declaration)
		}
	}
	return functions
}
