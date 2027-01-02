package slicetreeentity

import (
	"go/ast"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// DataRule checks a package of plain data types and their conversions.
type DataRule struct{ prefix string }

func NewDataRule(prefix string) DataRule { return DataRule{prefix: prefix} }

func (r DataRule) Check(role Role) []plugin.Finding {
	var findings []plugin.Finding
	for _, d := range role.Declarations() {
		switch node := d.Node.(type) {
		case *ast.TypeSpec:
			if _, contract := node.Type.(*ast.InterfaceType); contract || node.Assign.IsValid() {
				findings = append(findings, d.Finding(r.prefix+"-"+role.Name(), "define a concrete type"))
			}
		case *ast.FuncDecl:
			if node.Recv == nil && node.Name.Name == "init" {
				findings = append(findings, d.Finding(r.prefix+"-"+role.Name(), "remove the init function"))
			}
		case *ast.ValueSpec:
			if !d.Enum {
				findings = append(findings, d.Finding(r.prefix+"-"+role.Name(), "move the declaration into a function, or make it part of an enum"))
			}
		}
	}
	return findings
}
