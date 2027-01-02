package httpclient

import (
	"path"

	httpcliententity "github.com/frederik-jatzkowski/go-harness/internal/domain/httpclient/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Report lists the remote resources with their requests.
func (Service) Report(layer httpcliententity.HTTPClientLayer) plugin.Report {
	syntax := program.NewService()
	report := plugin.Report{Title: "HTTP clients"}
	for _, client := range layer.Clients() {
		var requests, dtos []plugin.Entry
		for _, operation := range client.Operations("client") {
			if method, ok := operation.Method("Client"); ok {
				requests = append(requests, method.Snippet())
			}
		}
		if len(requests) == 0 {
			requests = []plugin.Entry{{Name: "no requests", File: path.Join(client.Package().Dir, "client.go")}}
		}
		for _, role := range client.Roles() {
			for _, declaration := range role.Declarations() {
				dtos = append(dtos, declaration.Link())
			}
		}
		report.Sections = append(report.Sections, plugin.Section{Path: client.Path(), Groups: []plugin.Group{{Concept: "request", Entries: requests}, {Concept: "dto", Entries: dtos}}})
	}
	for _, pkg := range layer.Unchecked() {
		local := syntax.Relative(layer.Root(), pkg.Dir)
		report.Sections = append(report.Sections, plugin.Section{Path: local, Groups: []plugin.Group{{Concept: "unchecked", Entries: syntax.FileEntries(pkg)}}})
	}
	return report
}
