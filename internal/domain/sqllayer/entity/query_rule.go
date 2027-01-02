package sqllayerentity

import (
	"go/ast"
	"go/types"
	"path"
	"strings"

	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
	"golang.org/x/tools/go/types/typeutil"
)

// QueryRule checks where statements come from and how they are executed.
type QueryRule struct{}

// CheckTable checks the operations of a table.
func (r QueryRule) CheckTable(table slicetreeentity.Slice) []plugin.Finding {
	findings := r.CheckContext(table)
	queries := map[string]bool{}
	for _, d := range table.Declarations() {
		if _, ok := d.Node.(*ast.ValueSpec); ok {
			queries[d.Name] = true
		}
	}
	for _, operation := range table.Operations("table") {
		findings = append(findings, r.embeds(operation)...)
	}
	for _, d := range table.Declarations() {
		if len(r.Embeds([]plugin.Declaration{d})) > 0 && path.Base(d.File) == "table.go" {
			findings = append(findings, d.Finding("sql-file", "embed the statement in the operation file that runs it"))
		}
	}
	table.Inspect(func(_ plugin.Declaration, info *types.Info, node ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok || !executes(info, call) {
			return
		}
		id, ok := ast.Unparen(call.Args[1]).(*ast.Ident)
		if ok && queries[id.Name] {
			if object := info.Uses[id]; object != nil && object.Parent() == object.Pkg().Scope() {
				return
			}
		}
		findings = append(findings, table.Finding(call.Args[1], "sql-query", "pass the variable of an embedded .sql file"))
	})
	return findings
}

// CheckContext rejects database/sql calls that ignore cancellation.
func (QueryRule) CheckContext(slice slicetreeentity.Slice) []plugin.Finding {
	var findings []plugin.Finding
	slice.Inspect(func(_ plugin.Declaration, info *types.Info, node ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		function, ok := typeutil.Callee(info, call).(*types.Func)
		if !ok || function.Pkg() == nil || function.Pkg().Path() != "database/sql" || function.Signature().Recv() == nil {
			return
		}
		replacement := function.Name() + "Context"
		switch function.Name() {
		case "Begin":
			replacement = "BeginTx"
		case "Exec", "Ping", "Prepare", "Query", "QueryRow":
		default:
			return
		}
		findings = append(findings, slice.Finding(call, "sql-context", "use "+replacement))
	})
	return findings
}

// Embeds returns the files that the declarations embed, relative to the module.
func (QueryRule) Embeds(declarations []plugin.Declaration) []string {
	var files []string
	for _, d := range declarations {
		if _, ok := d.Node.(*ast.ValueSpec); !ok || d.Doc() == nil {
			continue
		}
		for _, comment := range d.Doc().List {
			if patterns, ok := strings.CutPrefix(comment.Text, "//go:embed "); ok {
				for _, pattern := range strings.Fields(patterns) {
					files = append(files, path.Join(path.Dir(d.File), strings.Trim(pattern, "\"`")))
				}
			}
		}
	}
	return files
}

func (r QueryRule) embeds(operation slicetreeentity.Operation) []plugin.Finding {
	var findings []plugin.Finding
	stem := strings.TrimSuffix(operation.File().Path, ".go")
	primary := false
	for _, d := range operation.Declarations() {
		spec, ok := d.Node.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, file := range r.Embeds([]plugin.Declaration{d}) {
			primary = primary || file == stem+".sql"
			if file != stem+".sql" && !(strings.HasPrefix(file, stem+"_") && strings.HasSuffix(file, ".sql")) {
				findings = append(findings, d.Finding("sql-file", "embed "+path.Base(stem)+".sql or "+path.Base(stem)+"_<part>.sql"))
			}
		}
		if id, ok := spec.Type.(*ast.Ident); !ok || id.Name != "string" || ast.IsExported(d.Name) {
			findings = append(findings, d.Finding("sql-file", "embed the statement in an unexported string variable"))
		}
	}
	if !primary {
		findings = append(findings, plugin.Finding{Position: fileposition(operation.File().Path), Rule: "sql-file", Message: "embed " + path.Base(stem) + ".sql"})
	}
	return findings
}

// executes reports calls such as QueryContext(ctx, query, ...), also through an
// interface. Prepared statements have no query parameter.
func executes(info *types.Info, call *ast.CallExpr) bool {
	function, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || len(call.Args) < 2 {
		return false
	}
	switch function.Name() {
	case "ExecContext", "PrepareContext", "QueryContext", "QueryRowContext":
	default:
		return false
	}
	parameters := function.Signature().Params()
	return parameters.Len() > 1 && types.Identical(parameters.At(1).Type(), types.Typ[types.String])
}
