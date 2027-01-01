package domainlayerentity

import (
	"fmt"
	"go/ast"

	domainlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type TypeCountRule struct{ config domainlayervalue.RuleOptions }

func NewTypeCountRule(config domainlayervalue.RuleOptions) TypeCountRule {
	return TypeCountRule{config: config}
}
func (r TypeCountRule) Check(pkg Package) []plugin.Finding {
	if r.config.MaxTypesPerFile == 0 {
		return nil
	}
	var findings []plugin.Finding
	count := map[string]int{}
	for _, decl := range pkg.Declarations() {
		if _, ok := decl.Node.(*ast.TypeSpec); !ok || ast.IsGenerated(decl.AST) {
			continue
		}
		count[decl.File]++
		if count[decl.File] > r.config.MaxTypesPerFile {
			findings = append(findings, plugin.Finding{Position: decl.Position, Rule: "domain-type-count", Message: fmt.Sprintf("move %s to a separate file; at most %d package-level types per file", decl.Name, r.config.MaxTypesPerFile)})
		}
	}
	return findings
}
