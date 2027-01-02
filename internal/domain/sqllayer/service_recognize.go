package sqllayer

import (
	"path"
	"strings"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	sqllayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/sqllayer/entity"
	sqllayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/sqllayer/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Recognize finds the database and table packages and the SQL files.
func (Service) Recognize(pass *plugin.Pass, options sqllayervalue.Options) (sqllayerentity.SQLLayer, []plugin.Finding) {
	found, findings := slicetree.NewService().Recognize(pass, slicetreevalue.Layout{
		Root: options.Path, Rule: "sql-layout", DepthOption: "max_table_depth", MaxDepth: options.MaxTableDepth,
		Container: true, Roles: []string{"row"},
	})
	checked := map[string]bool{}
	for _, dir := range pass.Directories() {
		checked[dir] = true
	}
	var files []string
	for _, file := range pass.Program.Paths {
		if checked[path.Dir(file)] && strings.HasSuffix(file, ".sql") {
			files = append(files, file)
		}
	}
	return sqllayerentity.NewSQLLayer(options.Path, found, files, pass.UncheckedPackages()), findings
}
