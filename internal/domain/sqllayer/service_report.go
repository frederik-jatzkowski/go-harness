package sqllayer

import (
	"path"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	sqllayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/sqllayer/entity"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Report lists the databases with their migrations and the tables with their
// operations and statements.
func (Service) Report(layer sqllayerentity.SQLLayer) plugin.Report {
	syntax := program.NewService()
	report := plugin.Report{Title: "SQL"}
	for _, database := range layer.Databases() {
		var migrations []plugin.Entry
		for _, file := range layer.Files() {
			if path.Dir(file) == path.Join(database.Package().Dir, "migrations") {
				migrations = append(migrations, plugin.Entry{Name: path.Base(file), File: file})
			}
		}
		report.Sections = append(report.Sections, plugin.Section{Path: database.Path(), Groups: []plugin.Group{
			{Concept: "database", Entries: syntax.OperationEntries(database.Declarations(), "Database", "")},
			{Concept: "migration", Entries: migrations},
		}})
	}
	for _, table := range layer.Tables() {
		entries := syntax.OperationEntries(table.Declarations(), "Table", "")
		var rows []plugin.Entry
		for _, role := range table.Roles() {
			for _, declaration := range role.Declarations() {
				rows = append(rows, declaration.Link())
			}
		}
		for i := range entries {
			for j := range entries[i].Children {
				method := &entries[i].Children[j]
				for _, operation := range table.Operations("table") {
					if operation.File().Path != method.File {
						continue
					}
					for _, file := range (sqllayerentity.QueryRule{}).Embeds(operation.Declarations()) {
						method.Children = append(method.Children, plugin.Entry{Name: path.Base(file), File: file})
					}
				}
			}
		}
		report.Sections = append(report.Sections, plugin.Section{Path: table.Path(), Groups: []plugin.Group{{Concept: "table", Entries: entries}, {Concept: "row", Entries: rows}}})
	}
	for _, pkg := range layer.Unchecked() {
		local := syntax.Relative(layer.Root(), pkg.Dir)
		report.Sections = append(report.Sections, plugin.Section{Path: local, Groups: []plugin.Group{{Concept: "unchecked", Entries: syntax.FileEntries(pkg)}}})
	}
	return report
}
