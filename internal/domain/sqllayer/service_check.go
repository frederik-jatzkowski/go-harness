package sqllayer

import (
	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	sqllayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/sqllayer/entity"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Check applies the rules to recognized databases and tables.
func (Service) Check(layer sqllayerentity.SQLLayer) []plugin.Finding {
	files, queries := sqllayerentity.FileRule{}, sqllayerentity.QueryRule{}
	findings := files.Check(layer)
	wiring := slicetreeentity.NewWiringRule("sql", "NewTable")
	database := slicetreeentity.NewSliceRule(slicetreevalue.Shape{Prefix: "sql", Type: "Database", AnyMainMethod: true, Embeds: true})
	for _, slice := range layer.Databases() {
		findings = append(findings, database.Check(slice)...)
		findings = append(findings, wiring.Check(slice)...)
		findings = append(findings, queries.CheckContext(slice)...)
		findings = append(findings, files.CheckRoles(slice)...)
	}
	table := slicetreeentity.NewSliceRule(slicetreevalue.Shape{Prefix: "sql", Type: "Table", Embeds: true})
	for _, slice := range layer.Tables() {
		findings = append(findings, table.Check(slice)...)
		findings = append(findings, wiring.Check(slice)...)
		findings = append(findings, queries.CheckTable(slice)...)
		for _, role := range slice.Roles() {
			findings = append(findings, slicetreeentity.NewDataRule("sql").Check(role)...)
		}
	}
	return findings
}
