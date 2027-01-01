package domainlayerentity

import (
	"go/token"
	"path"

	domainlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type SliceReadmeRule struct{ config domainlayervalue.RuleOptions }

func NewSliceReadmeRule(config domainlayervalue.RuleOptions) SliceReadmeRule {
	return SliceReadmeRule{config: config}
}
func (r SliceReadmeRule) Check(layer DomainLayer) []plugin.Finding {
	if !r.config.RequireSliceReadme {
		return nil
	}
	var findings []plugin.Finding
	for slice := range layer.AllSlices() {
		if slice.Path() != "." && !slice.HasReadme() {
			findings = append(findings, plugin.Finding{Position: token.Position{Filename: path.Join(layer.Root(), slice.Path(), "README.md")}, Rule: "domain-readme", Message: "add a README.md for this domain slice"})
		}
	}
	return findings
}
