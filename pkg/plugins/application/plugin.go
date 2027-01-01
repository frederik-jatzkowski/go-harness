// Package application provides the curated plugin for an application layer of
// Apps with use cases, DTOs, and mappings.
package application

import (
	_ "embed"
	"go/types"
	"strings"
	"text/template"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/applicationlayer"
	applicationlayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/applicationlayer/entity"
	applicationlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/applicationlayer/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugins/domain"
)

// Name is the configuration key of the plugin.
const Name = "application"

//go:embed reference.md.tmpl
var reference string

type application struct{}

type instance struct {
	service applicationlayer.Service
	options applicationlayervalue.Options
	layer   applicationlayerentity.ApplicationLayer
}

// New returns the application plugin. It also checks the validation of domain
// inputs if the domain plugin is enabled.
func New() plugin.Plugin { return application{} }

func (application) Name() string { return Name }

func (application) New(config plugin.Config) (plugin.Instance, error) {
	options := applicationlayervalue.DefaultOptions()
	if err := config.Decode(&options); err != nil {
		return nil, err
	}
	return &instance{service: applicationlayer.NewService(), options: options}, nil
}

func (i *instance) Claims() []plugin.Claim {
	return []plugin.Claim{{Path: i.options.Path, Unchecked: i.options.Unchecked}}
}

func (i *instance) Recognize(pass *plugin.Pass) {
	layer, findings := i.service.Recognize(pass, i.options)
	i.layer = layer
	pass.Report(findings...)
}

func (i *instance) Check(pass *plugin.Pass) {
	isDomainValue := func(types.Type) bool { return false }
	if values, ok := plugin.Import[domain.Values](pass); ok {
		isDomainValue = values.Contains
	}
	pass.Report(i.service.Check(i.layer, pass.Enums(), i.options, isDomainValue)...)
}

func (i *instance) Concepts() []string { return []string{"app", "dto", "mapping", "unchecked"} }

func (i *instance) Report(*plugin.Pass) (plugin.Report, error) {
	return i.service.Report(i.layer), nil
}

func (i *instance) Skill(context plugin.SkillContext) (plugin.Skill, error) {
	compiled, err := template.New(Name).Parse(strings.ReplaceAll(reference, "\r\n", "\n"))
	if err != nil {
		return plugin.Skill{}, err
	}
	view := struct {
		applicationlayervalue.Options
		Domain bool
	}{i.options, context.Enabled(domain.Name)}
	var text strings.Builder
	if err := compiled.Execute(&text, view); err != nil {
		return plugin.Skill{}, err
	}
	return plugin.Skill{
		Title: "Application",
		Summary: "Application features live in `" + i.options.Path + "/<feature>`. Each has one App with its\n" +
			"use cases, and optional `dto` and `mapping` packages.",
		Reference: text.String(),
	}, nil
}
