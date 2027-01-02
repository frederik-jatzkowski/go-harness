// Package cobra provides the curated plugin for command-line interfaces built with cobra.
package cobra

import (
	_ "embed"
	"strings"
	"text/template"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/cobralayer"
	cobralayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/cobralayer/entity"
	cobralayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/cobralayer/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Name is the configuration key of the plugin.
const Name = "cobra"

//go:embed reference.md.tmpl
var reference string

type cobra struct{}

type instance struct {
	service cobralayer.Service
	options cobralayervalue.Options
	layer   cobralayerentity.CobraLayer
}

// New returns the cobra plugin.
func New() plugin.Plugin { return cobra{} }

func (cobra) Name() string { return Name }

func (cobra) New(config plugin.Config) (plugin.Instance, error) {
	options := cobralayervalue.DefaultOptions()
	if err := config.Decode(&options); err != nil {
		return nil, err
	}
	service := cobralayer.NewService()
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
}

func (i *instance) Check(pass *plugin.Pass) { pass.Report(i.service.Check(i.layer)...) }

func (i *instance) Concepts() []string { return []string{"command", "unchecked"} }

func (i *instance) Report(*plugin.Pass) (plugin.Report, error) {
	return i.service.Report(i.layer), nil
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
		Title: "Commands",
		Summary: "Commands live in `" + i.options.Path + "`. Each subcommand has a package in the directory\n" +
			"of its parent command.",
		Reference: text.String(),
	}, nil
}
