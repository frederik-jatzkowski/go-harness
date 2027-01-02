package sqllayerentity

import (
	"fmt"
	"go/token"
	"path"
	"regexp"
	"slices"

	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// FileRule checks that every SQL file is a migration or belongs to an operation.
type FileRule struct{}

func (FileRule) Check(layer SQLLayer) []plugin.Finding {
	var findings []plugin.Finding
	embedded := map[string]bool{}
	for _, slice := range slices.Concat(layer.Databases(), layer.Tables()) {
		for _, file := range (QueryRule{}).Embeds(slice.Declarations()) {
			embedded[file] = true
		}
	}
	migrations := map[string]bool{}
	for _, database := range layer.Databases() {
		migrations[path.Join(database.Package().Dir, "migrations")] = true
	}
	name := regexp.MustCompile(`^(\d+)_[a-z0-9_]+(\.up|\.down)?\.sql$`)
	seen := map[string]string{}
	width := map[string]int{}
	for _, file := range layer.Files() {
		report := func(rule, format string, args ...any) {
			findings = append(findings, plugin.Finding{Position: fileposition(file), Rule: rule, Message: fmt.Sprintf(format, args...)})
		}
		dir := path.Dir(file)
		if !migrations[dir] {
			if !embedded[file] {
				report("sql-file", "embed the file in a table operation, or move it to the migrations directory of a database")
			}
			continue
		}
		parts := name.FindStringSubmatch(path.Base(file))
		if parts == nil {
			report("sql-migration", "use a name like 0001_create_orders.sql")
			continue
		}
		if expected, ok := width[dir]; ok && expected != len(parts[1]) {
			report("sql-migration", "use %d digits like the other migrations", expected)
			continue
		}
		width[dir] = len(parts[1])
		key := dir + "/" + parts[1] + parts[2]
		if other, ok := seen[key]; ok {
			report("sql-migration", "use another number than %s", path.Base(other))
			continue
		}
		seen[key] = file
	}
	return findings
}

// CheckRoles rejects row packages that belong to no table.
func (FileRule) CheckRoles(database slicetreeentity.Slice) []plugin.Finding {
	var findings []plugin.Finding
	for _, role := range database.Roles() {
		findings = append(findings, plugin.Finding{Position: fileposition(role.Package().Dir), Rule: "sql-row", Message: "move the package into the directory of a table"})
	}
	return findings
}

func fileposition(file string) token.Position { return token.Position{Filename: file} }
