package repositoryruleentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/ast"
)

type Rule struct{}

func (Rule) Check(repository modelentity.Repository) []modelvalue.Diagnostic {
	d := repository.Declaration()
	spec := d.Node.(*ast.TypeSpec)
	if _, ok := ast.Unparen(spec.Type).(*ast.InterfaceType); ok && !spec.Assign.IsValid() {
		return nil
	}
	return []modelvalue.Diagnostic{{Position: d.Position, Rule: "repository", Message: "use an explicit named interface"}}
}
