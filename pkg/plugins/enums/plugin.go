// Package enums provides the curated plugin for module-wide enum rules.
package enums

import (
	_ "embed"
	"strings"
	"text/template"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/enums"
	enumsvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/enums/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Name is the configuration key of the plugin.
const Name = "enums"

//go:embed reference.md.tmpl
var reference string

type enumRules struct{}

type instance struct{ options enumsvalue.Options }

// New returns the enums plugin. It claims no directories and checks the whole
// module, including unchecked packages.
func New() plugin.Plugin { return enumRules{} }

func (enumRules) Name() string { return Name }

func (enumRules) New(config plugin.Config) (plugin.Instance, error) {
	options := enumsvalue.DefaultOptions()
	if err := config.Decode(&options); err != nil {
		return nil, err
	}
	return instance{options}, nil
}

func (enumRules) Permissions() []plugin.Permission {
	return []plugin.Permission{
		{Key: "enum_existence", Label: "Enum existence", Action: "introduce or remove enum types"},
		{Key: "enum_definition", Label: "Enum definition", Action: "change enum type names, membership, member names, or underlying values"},
	}
}

func (i instance) Check(pass *plugin.Pass) {
	for _, enum := range pass.Program.Enums {
		pass.Report(enums.NewService().Check(enum, i.options)...)
	}
}

func (i instance) Skill(plugin.SkillContext) (plugin.Skill, error) {
	compiled, err := template.New(Name).Parse(strings.ReplaceAll(reference, "\r\n", "\n"))
	if err != nil {
		return plugin.Skill{}, err
	}
	var text strings.Builder
	if err := compiled.Execute(&text, i.options); err != nil {
		return plugin.Skill{}, err
	}
	return plugin.Skill{
		Title:     "Enums",
		Summary:   "Enum rules apply to the whole module, including unchecked packages.",
		Reference: text.String(),
	}, nil
}
