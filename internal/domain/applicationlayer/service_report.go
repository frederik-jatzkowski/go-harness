package applicationlayer

import (
	"strings"

	applicationlayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/applicationlayer/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Report describes the Apps of a recognized layer.
func (Service) Report(layer applicationlayerentity.ApplicationLayer) plugin.Report {
	syntax := program.NewService()
	sections := map[string][]plugin.Group{}
	for _, app := range layer.Apps() {
		var dtos, mappings []plugin.Entry
		for _, item := range app.DTOs() {
			dtos = append(dtos, item.Declaration().Link())
		}
		for _, item := range app.Mappings() {
			mappings = append(mappings, item.Declaration().Link())
		}
		sections[syntax.Relative(layer.Root(), app.Path())] = []plugin.Group{
			{Concept: "app", Entries: syntax.OperationEntries(app.Declarations(), "App", "")},
			{Concept: "dto", Entries: dtos}, {Concept: "mapping", Entries: mappings},
		}
	}
	for _, pkg := range layer.Unchecked() {
		local := syntax.Relative(layer.Root(), pkg.Dir)
		section := "."
		if app, _, nested := strings.Cut(local, "/"); nested {
			section = app
		}
		sections[section] = append(sections[section], plugin.Group{Concept: "unchecked", Directory: local, Entries: syntax.FileEntries(pkg)})
	}
	report := plugin.Report{Title: "Application"}
	for name, groups := range sections {
		report.Sections = append(report.Sections, plugin.Section{Path: name, Groups: groups})
	}
	return report
}
