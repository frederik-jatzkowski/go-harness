package slicereadmeentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/slicereadme/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/token"
	"path"
)

type Rule struct{ config slicereadmevalue.Config }

func NewRule(config slicereadmevalue.Config) Rule { return Rule{config: config} }
func (r Rule) Check(layer modelentity.DomainLayer) []modelvalue.Diagnostic {
	if !r.config.RequireSliceReadme {
		return nil
	}
	var findings []modelvalue.Diagnostic
	for slice := range layer.AllSlices() {
		if slice.Path() != "." && !slice.HasReadme() {
			findings = append(findings, modelvalue.Diagnostic{Position: token.Position{Filename: path.Join(layer.Root(), slice.Path(), "README.md")}, Rule: "domain-readme", Message: "add a README.md for this domain slice"})
		}
	}
	return findings
}
