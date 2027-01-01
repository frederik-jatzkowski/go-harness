package applicationlayerentity

import (
	"go/ast"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type MappingRule struct{}

func (MappingRule) Check(mapping Mapping) []plugin.Finding {
	d := mapping.Declaration()
	if fn, ok := d.Node.(*ast.FuncDecl); ok && fn.Recv == nil {
		return nil
	}
	return []plugin.Finding{{Position: d.Position, Rule: "mapping", Message: "use a free mapping function"}}
}
