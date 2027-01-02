// Package sql provides the curated plugin for database access built with database/sql.
package sql

import (
	_ "embed"
	"strings"
	"text/template"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/sqllayer"
	sqllayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/sqllayer/entity"
	sqllayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/sqllayer/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Name is the configuration key of the plugin.
const Name = "sql"

//go:embed reference.md.tmpl
var reference string

type sql struct{}

type instance struct {
	service sqllayer.Service
	options sqllayervalue.Options
	layer   sqllayerentity.SQLLayer
}

// New returns the sql plugin.
func New() plugin.Plugin { return sql{} }

func (sql) Name() string { return Name }

func (sql) New(config plugin.Config) (plugin.Instance, error) {
	options := sqllayervalue.DefaultOptions()
	if err := config.Decode(&options); err != nil {
		return nil, err
	}
	service := sqllayer.NewService()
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

func (i *instance) Concepts() []string {
	return []string{"database", "migration", "table", "row", "unchecked"}
}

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
		Title: "SQL",
		Summary: "Database access lives in `" + i.options.Path + "/<database>/<table>`. Each operation has a\n" +
			"Go file and an embedded .sql file.",
		Reference: text.String(),
	}, nil
}
