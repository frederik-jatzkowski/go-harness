package domainlayerentity

import (
	"go/ast"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type RepositoryRule struct{}

func (RepositoryRule) Check(repository Repository) []plugin.Finding {
	d := repository.Declaration()
	spec := d.Node.(*ast.TypeSpec)
	if _, ok := ast.Unparen(spec.Type).(*ast.InterfaceType); ok && !spec.Assign.IsValid() {
		return nil
	}
	return []plugin.Finding{{Position: d.Position, Rule: "repository", Message: "use an explicit named interface"}}
}
