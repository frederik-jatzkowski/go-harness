package typecountentity

import (
	"fmt"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/typecount/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/ast"
)

type Rule struct{ config typecountvalue.Config }

func NewRule(config typecountvalue.Config) Rule { return Rule{config: config} }
func (r Rule) Check(pkg modelentity.Package) []modelvalue.Diagnostic {
	if r.config.MaxTypesPerFile == 0 {
		return nil
	}
	var findings []modelvalue.Diagnostic
	count := map[string]int{}
	for _, decl := range pkg.Declarations() {
		if _, ok := decl.Node.(*ast.TypeSpec); !ok || ast.IsGenerated(decl.AST) {
			continue
		}
		count[decl.File]++
		if count[decl.File] > r.config.MaxTypesPerFile {
			findings = append(findings, modelvalue.Diagnostic{Position: decl.Position, Rule: "domain-type-count", Message: fmt.Sprintf("move %s to a separate file; at most %d package-level types per file", decl.Name, r.config.MaxTypesPerFile)})
		}
	}
	return findings
}
