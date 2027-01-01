package applicationlayer

import (
	"go/types"

	applicationlayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/applicationlayer/entity"
	applicationlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/applicationlayer/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Check applies the configured rules to a recognized layer. enums lists the
// enums declared in its checked packages.
func (Service) Check(layer applicationlayerentity.ApplicationLayer, enums []plugin.Enum, options applicationlayervalue.Options, isDomainValue func(types.Type) bool) []plugin.Finding {
	var findings []plugin.Finding
	placed := map[string]bool{}
	for _, app := range layer.Apps() {
		placed[app.Path()+"/dto"] = true
		findings = append(findings, applicationlayerentity.NewAppRule(options.Rules.App).Check(app, isDomainValue)...)
		for _, dto := range app.DTOs() {
			findings = append(findings, applicationlayerentity.NewDTORule(options.Rules.DTO).Check(dto)...)
		}
		for _, mapping := range app.Mappings() {
			findings = append(findings, applicationlayerentity.MappingRule{}.Check(mapping)...)
		}
	}
	for _, enum := range enums {
		if !placed[enum.Dir] {
			findings = append(findings, plugin.Finding{Position: enum.Position, Rule: "enum-location", Message: "declare " + enum.Type.Obj().Name() + " and its members in a dto package"})
		}
	}
	return findings
}
