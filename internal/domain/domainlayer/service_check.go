package domainlayer

import (
	domainlayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/entity"
	domainlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Check applies the configured rules to a recognized layer. enums lists the
// enums declared in its checked packages.
func (Service) Check(layer domainlayerentity.DomainLayer, enums []plugin.Enum, options domainlayervalue.Options) []plugin.Finding {
	findings := domainlayerentity.NewSliceReadmeRule(options.Rules).Check(layer)
	signatureRule := domainlayerentity.NewSignatureRule(options)
	typeCountRule := domainlayerentity.NewTypeCountRule(options.Rules)
	valueRule := domainlayerentity.NewValueRule(options.Rules.Value)
	roles := map[string]string{}
	for _, pkg := range layer.Packages() {
		roles[pkg.Path()] = pkg.Role()
		findings = append(findings, signatureRule.Check(pkg)...)
		findings = append(findings, typeCountRule.Check(pkg)...)
		if pkg.Role() == "value" {
			for _, declaration := range pkg.Declarations() {
				findings = append(findings, valueRule.CheckValidation(declaration, layer)...)
			}
		}
	}
	for _, enum := range enums {
		if roles[enum.Dir] != "value" {
			findings = append(findings, plugin.Finding{Position: enum.Position, Rule: "enum-location", Message: "declare " + enum.Type.Obj().Name() + " and its members in a value package"})
		}
	}
	for _, item := range layer.Services() {
		findings = append(findings, domainlayerentity.NewServiceRule(options.Rules.Service).Check(item, layer)...)
	}
	for _, item := range layer.Entities() {
		findings = append(findings, domainlayerentity.NewEntityRule(options.Rules.Entity).Check(item, layer.Module())...)
	}
	for _, item := range layer.Values() {
		findings = append(findings, valueRule.Check(item, layer.Module())...)
	}
	for _, item := range layer.Repositories() {
		findings = append(findings, domainlayerentity.RepositoryRule{}.Check(item)...)
	}
	return findings
}
