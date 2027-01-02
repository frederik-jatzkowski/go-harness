package httpserver

import (
	"path"
	"strings"

	httpserverentity "github.com/frederik-jatzkowski/go-harness/internal/domain/httpserver/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Report lists the routes with their operations.
func (Service) Report(server httpserverentity.HTTPServer) plugin.Report {
	syntax := program.NewService()
	report := plugin.Report{Title: "HTTP server"}
	rule := httpserverentity.NewRouteRule(server.BasePath())
	for _, handler := range server.Handlers() {
		route := rule.Expected(handler)
		patterns := map[string]string{}
		for _, registration := range rule.Registrations(handler) {
			patterns[registration.Operation()] = registration.Pattern()
			if _, actual, ok := strings.Cut(registration.Pattern(), " "); ok {
				route = actual
			}
		}
		var operations, dtos, middleware []plugin.Entry
		for _, operation := range handler.Operations("handler") {
			if method, ok := operation.Method("Handler"); ok {
				entry := method.Snippet()
				entry.Name = strings.ToUpper(operation.Name()) + " " + route
				if pattern := patterns[method.Name]; pattern != "" {
					entry.Name = pattern
				}
				operations = append(operations, entry)
			}
		}
		if len(operations) == 0 {
			operations = []plugin.Entry{{Name: "no operations", File: path.Join(handler.Package().Dir, "handler.go")}}
		}
		for _, role := range handler.Roles() {
			for _, declaration := range role.Declarations() {
				if role.Name() == "middleware" {
					middleware = append(middleware, declaration.Link())
				} else {
					dtos = append(dtos, declaration.Link())
				}
			}
		}
		report.Sections = append(report.Sections, plugin.Section{Path: route, Groups: []plugin.Group{
			{Concept: "route", Entries: operations}, {Concept: "dto", Entries: dtos}, {Concept: "middleware", Entries: middleware},
		}})
	}
	for _, pkg := range server.Unchecked() {
		local := syntax.Relative(server.Root(), pkg.Dir)
		report.Sections = append(report.Sections, plugin.Section{Path: local, Groups: []plugin.Group{{Concept: "unchecked", Entries: syntax.FileEntries(pkg)}}})
	}
	return report
}
