// Package domain provides the curated plugin for a domain layer of feature
// slices with services, entities, values, and repositories.
package domain

import (
	_ "embed"
	"go/types"
	"strings"
	"text/template"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer"
	domainlayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/entity"
	domainlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Name is the configuration key of the plugin.
const Name = "domain"

//go:embed reference.md.tmpl
var reference string

// Values identifies the recognized domain value types. The plugin exports it, so
// other plugins can read it with plugin.Import[domain.Values].
type Values struct {
	layer domainlayerentity.DomainLayer
}

// Contains reports whether a type is declared in a domain value package.
func (v Values) Contains(typ types.Type) bool { return v.layer.IsDomainValue(typ) }

type domain struct{}

type instance struct {
	service domainlayer.Service
	options domainlayervalue.Options
	layer   domainlayerentity.DomainLayer
}

// New returns the domain plugin.
func New() plugin.Plugin { return domain{} }

func (domain) Name() string { return Name }

func (domain) New(config plugin.Config) (plugin.Instance, error) {
	options := domainlayervalue.DefaultOptions()
	if err := config.Decode(&options); err != nil {
		return nil, err
	}
	service := domainlayer.NewService()
	if err := service.ValidateOptions(options); err != nil {
		return nil, err
	}
	return &instance{service: service, options: options}, nil
}

func (i *instance) Claims() []plugin.Claim {
	return []plugin.Claim{{Path: i.options.Path, Unchecked: i.options.Unchecked}}
}

func (i *instance) Recognize(pass *plugin.Pass) {
	layer, findings := i.service.Recognize(pass, i.options)
	i.layer = layer
	pass.Report(findings...)
	plugin.Export(pass, Values{layer})
}

func (i *instance) Check(pass *plugin.Pass) {
	pass.Report(i.service.Check(i.layer, pass.Enums(), i.options)...)
}

func (i *instance) Concepts() []string {
	return []string{"service", "repo", "entity", "value", "config", "unchecked"}
}

func (i *instance) Report(pass *plugin.Pass) (plugin.Report, error) {
	return i.service.Report(i.layer, pass.Program), nil
}

func (i *instance) Skill(plugin.SkillContext) (plugin.Skill, error) {
	compiled, err := template.New(Name).Parse(strings.ReplaceAll(reference, "\r\n", "\n"))
	if err != nil {
		return plugin.Skill{}, err
	}
	var text strings.Builder
	if err := compiled.Execute(&text, i.options); err != nil {
		return plugin.Skill{}, err
	}
	return plugin.Skill{
		Title: "Domain",
		Summary: "Domain features live in `" + i.options.Path + "/<feature>`. Put processes at the slice\n" +
			"root and entities, values, config structs, and repository contracts in role directories.",
		Reference: text.String(),
	}, nil
}
