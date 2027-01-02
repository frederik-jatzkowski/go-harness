// Package httpserver provides the curated plugin for HTTP handlers built with net/http.
package httpserver

import (
	_ "embed"
	"strings"
	"text/template"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/httpserver"
	httpserverentity "github.com/frederik-jatzkowski/go-harness/internal/domain/httpserver/entity"
	httpservervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/httpserver/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Name is the configuration key of the plugin.
const Name = "http_server"

//go:embed reference.md.tmpl
var reference string

type httpServer struct{}

type instance struct {
	service httpserver.Service
	options httpservervalue.Options
	layer   httpserverentity.HTTPServer
}

// New returns the http_server plugin.
func New() plugin.Plugin { return httpServer{} }

func (httpServer) Name() string { return Name }

func (httpServer) New(config plugin.Config) (plugin.Instance, error) {
	options := httpservervalue.DefaultOptions()
	if err := config.Decode(&options); err != nil {
		return nil, err
	}
	service := httpserver.NewService()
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

func (i *instance) Concepts() []string { return []string{"route", "dto", "middleware", "unchecked"} }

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
		Title: "HTTP server",
		Summary: "HTTP handlers live in `" + i.options.Path + "`. Directories mirror the route, and each\n" +
			"HTTP method has its own file.",
		Reference: text.String(),
	}, nil
}
