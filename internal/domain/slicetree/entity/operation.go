package slicetreeentity

import (
	"go/ast"

	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Operation is a file that is named after the method it contains.
type Operation struct {
	name         string
	file         plugin.File
	declarations []plugin.Declaration
}

func NewOperation(name string, file plugin.File, declarations []plugin.Declaration) Operation {
	return Operation{name: name, file: file, declarations: declarations}
}
func (e Operation) Name() string                       { return e.name }
func (e Operation) File() plugin.File                  { return e.file }
func (e Operation) Declarations() []plugin.Declaration { return e.declarations }

// Method returns the method that the file is named after.
func (e Operation) Method(receiver string) (plugin.Declaration, bool) {
	for _, declaration := range e.declarations {
		if _, ok := declaration.Node.(*ast.FuncDecl); ok && declaration.Receiver == receiver && slicetreevalue.Name(declaration.Name).Matches(slicetreevalue.Name(e.name)) {
			return declaration, true
		}
	}
	return plugin.Declaration{}, false
}
