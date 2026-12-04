package mappingentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/ast"
)

type Rule struct{}

func (Rule) Check(mapping modelentity.Mapping) []modelvalue.Diagnostic {
	d := mapping.Declaration()
	if fn, ok := d.Node.(*ast.FuncDecl); ok && fn.Recv == nil {
		return nil
	}
	return []modelvalue.Diagnostic{{Position: d.Position, Rule: "mapping", Message: "use a free mapping function"}}
}
