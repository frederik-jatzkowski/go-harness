package cobralayer

import (
	"path"
	"strings"

	cobralayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/cobralayer/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Report lists the commands with their usage lines and steps.
func (Service) Report(layer cobralayerentity.CobraLayer) plugin.Report {
	syntax := program.NewService()
	report := plugin.Report{Title: "Commands"}
	names := map[string]string{}
	for _, command := range layer.Commands() {
		use := cobralayerentity.CommandRule{}.Use(command)
		name, arguments, _ := strings.Cut(use, " ")
		if name == "" {
			name = path.Base(command.Package().Dir)
		}
		if command.Path() != "." {
			name = names[path.Dir(command.Path())] + " " + name
		}
		names[command.Path()] = name
		var entries []plugin.Entry
		for _, declaration := range command.Declarations() {
			if declaration.Name == "NewCommand" && declaration.Receiver == "" {
				entry := declaration.Snippet()
				entry.Name = strings.TrimSpace(name + " " + arguments)
				for _, operation := range command.Operations("command") {
					if step, ok := operation.Method("Command"); ok {
						entry.Children = append(entry.Children, step.Link())
					}
				}
				entries = append(entries, entry)
			}
		}
		report.Sections = append(report.Sections, plugin.Section{Path: name, Groups: []plugin.Group{{Concept: "command", Entries: entries}}})
	}
	for _, pkg := range layer.Unchecked() {
		local := syntax.Relative(layer.Root(), pkg.Dir)
		report.Sections = append(report.Sections, plugin.Section{Path: local, Groups: []plugin.Group{{Concept: "unchecked", Entries: syntax.FileEntries(pkg)}}})
	}
	return report
}
