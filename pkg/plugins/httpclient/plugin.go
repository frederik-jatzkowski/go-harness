// Package httpclient provides the curated plugin for clients of HTTP APIs built with net/http.
package httpclient

import (
	_ "embed"
	"strings"
	"text/template"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/httpclient"
	httpcliententity "github.com/frederik-jatzkowski/go-harness/internal/domain/httpclient/entity"
	httpclientvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/httpclient/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Name is the configuration key of the plugin.
const Name = "http_client"

//go:embed reference.md.tmpl
var reference string

type httpClient struct{}

type instance struct {
	service httpclient.Service
	options httpclientvalue.Options
	layer   httpcliententity.HTTPClientLayer
}

// New returns the http_client plugin.
func New() plugin.Plugin { return httpClient{} }

func (httpClient) Name() string { return Name }

func (httpClient) New(config plugin.Config) (plugin.Instance, error) {
	options := httpclientvalue.DefaultOptions()
	if err := config.Decode(&options); err != nil {
		return nil, err
	}
	service := httpclient.NewService()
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

func (i *instance) Concepts() []string { return []string{"request", "dto", "unchecked"} }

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
		Title: "HTTP clients",
		Summary: "Clients of remote HTTP APIs live in `" + i.options.Path + "/<api>`. Directories follow the\n" +
			"resources of the API, and each HTTP method has its own file.",
		Reference: text.String(),
	}, nil
}
