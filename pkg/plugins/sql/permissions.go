package sql

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

func (sql) Permissions() []plugin.Permission {
	return []plugin.Permission{
		{Key: "database_existence", Label: "Database existence", Action: "introduce or remove databases"},
		{Key: "database_definition", Label: "Database definition", Action: "change Database fields, constructors, or transaction handling"},
		{Key: "table_existence", Label: "Table existence", Action: "introduce or remove table packages"},
		{Key: "table_definition", Label: "Table definition", Action: "change Table fields, dependencies, or constructors"},
		{Key: "query_existence", Label: "Query existence", Action: "introduce or remove table operations and their statements"},
		{Key: "query_definition", Label: "Query definition", Action: "change SQL statements or the signatures of table operations"},
		{Key: "row_existence", Label: "Row existence", Action: "introduce or remove row types"},
		{Key: "row_definition", Label: "Row definition", Action: "change row types or their conversions"},
		{Key: "migration_existence", Label: "Migration existence", Action: "add migrations", Default: "avoid"},
		{Key: "migration_definition", Label: "Migration definition", Action: "change, renumber, or remove existing migrations", Default: "avoid"},
	}
}
