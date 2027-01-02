package harness_test

import (
	"bytes"
	"maps"
	"strings"
	"testing"
)

// edit changes one file of a valid module. An empty old string replaces the whole
// file, and an empty result removes it.
type edit struct{ file, old, new string }

type adapterCase struct {
	name, options string
	edits         []edit
	// want is a finding, or empty if the module must pass.
	want string
}

func testAdapter(t *testing.T, plugin string, valid map[string]string, cases []adapterCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := maps.Clone(valid)
			files["go-harness.yaml"] = "plugins:\n  " + plugin + ":\n    path: adapter\n" + tc.options
			for _, change := range tc.edits {
				content := change.new
				if change.old != "" {
					if !strings.Contains(files[change.file], change.old) {
						t.Fatalf("%s does not contain %q", change.file, change.old)
					}
					content = strings.ReplaceAll(files[change.file], change.old, change.new)
				}
				files[change.file] = content
				if content == "" {
					delete(files, change.file)
				}
			}
			var stdout, stderr bytes.Buffer
			code := runDefault([]string{"check", "--root", fixture(t, files)}, &stdout, &stderr)
			if tc.want == "" && code != 0 || tc.want != "" && (code != 1 || !strings.Contains(stderr.String(), tc.want)) {
				t.Fatalf("exit %d, want %q:\n%s", code, tc.want, &stderr)
			}
			if count := strings.Count(strings.TrimSpace(stderr.String()), "\n") + 1; tc.want != "" && count != 1 {
				t.Errorf("want one finding, got %d:\n%s", count, &stderr)
			}
		})
	}
}

var handlers = map[string]string{
	"go.mod":                              "module example.com/shop\n\ngo 1.27.1\n",
	"adapter/handler.go":                  "package adapter\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/shop/adapter/middleware\"\n\t\"example.com/shop/adapter/orders\"\n)\n\ntype Handler struct{ orders orders.Handler }\n\nfunc NewHandler() Handler { return Handler{orders.NewHandler()} }\n\nfunc (h Handler) Register(mux *http.ServeMux) {\n\tmux.Handle(\"GET /{$}\", middleware.Log(http.HandlerFunc(h.Get)))\n\th.orders.Register(mux)\n}\n",
	"adapter/handler_get.go":              "package adapter\n\nimport \"net/http\"\n\nfunc (Handler) Get(w http.ResponseWriter, r *http.Request) {}\n",
	"adapter/middleware/log.go":           "package middleware\n\nimport (\n\t\"context\"\n\t\"net/http\"\n)\n\ntype key struct{}\n\nfunc Log(next http.Handler) http.Handler { return next }\n\nfunc Limit(n int) func(http.Handler) http.Handler { return Log }\n\nfunc User(ctx context.Context) string { return \"\" }\n",
	"adapter/orders/handler.go":           "package orders\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/shop/adapter/orders/byid\"\n)\n\ntype Store interface{ Load() error }\n\ntype Handler struct{ item byid.Handler }\n\nfunc NewHandler() Handler { return Handler{byid.NewHandler()} }\n\nfunc (h Handler) Register(mux *http.ServeMux) {\n\tmux.HandleFunc(\"POST /orders\", h.Post)\n\th.item.Register(mux)\n}\n",
	"adapter/orders/handler_post.go":      "package orders\n\nimport \"net/http\"\n\nfunc (Handler) Post(w http.ResponseWriter, r *http.Request) {}\n\nfunc (Handler) decode() {}\n",
	"adapter/orders/handler_post_test.go": "package orders_test\n",
	"adapter/orders/dto/order.go":         "package dto\n\ntype Order struct{ ID string }\n\ntype Kind uint8\n\nconst (\n\t_ Kind = iota\n\tRush\n)\n\nfunc NewOrder(id string) Order { return Order{id} }\n",
	"adapter/orders/byid/handler.go":      "package byid\n\nimport \"net/http\"\n\ntype Handler struct{}\n\nfunc NewHandler() Handler { return Handler{} }\n\nfunc (h Handler) Register(mux *http.ServeMux) { mux.HandleFunc(\"GET /orders/{id}\", h.Get) }\n",
	"adapter/orders/byid/handler_get.go":  "package byid\n\nimport \"net/http\"\n\nfunc (Handler) Get(w http.ResponseWriter, r *http.Request) {}\n",
}

// handlerAt replaces the item handler by one in another directory.
func handlerAt(name, pattern string) []edit {
	return []edit{
		{"adapter/orders/byid/handler.go", "", ""}, {"adapter/orders/byid/handler_get.go", "", ""},
		{"adapter/orders/handler.go", "byid", name},
		{"adapter/orders/" + name + "/handler.go", "", strings.NewReplacer("byid", name, "GET /orders/{id}", pattern).Replace(handlers["adapter/orders/byid/handler.go"])},
		{"adapter/orders/" + name + "/handler_get.go", "", strings.ReplaceAll(handlers["adapter/orders/byid/handler_get.go"], "byid", name)},
	}
}

func TestHTTPServer(t *testing.T) {
	const root, orders, item = "adapter/handler.go", "adapter/orders/handler.go", "adapter/orders/byid/handler.go"
	testAdapter(t, "http_server", handlers, []adapterCase{
		{"valid", "", nil, ""},
		{"depth at the limit", "    max_route_depth: 2\n", nil, ""},
		{"depth above the limit", "    max_route_depth: 1\n", nil, "handler.go:1:1: [http-server-layout] nesting exceeds max_route_depth of 1"},
		{"separators", "", handlerAt("lineitems", "GET /orders/line-items"), ""},
		{"keyword", "", handlerAt("import_", "GET /orders/import"), ""},
		{"catch-all", "", handlerAt("bypath", "GET /orders/{path...}"), ""},
		{"literal starting with by", "", handlerAt("bypass", "GET /orders/bypass"), ""},
		{"wrong directory", "", handlerAt("lines", "GET /orders/items"), "[http-server-route] use the path /orders/lines"},
		{"wrong wildcard", "", []edit{{item, "{id}", "{order}"}}, "[http-server-route] use the path /orders/{id}"},
		{"trailing slash", "", []edit{{orders, "POST /orders", "POST /orders/"}}, "[http-server-route] use the path /orders"},
		{"root subtree", "", []edit{{root, "/{$}", "/"}}, "[http-server-route] use the path /{$}"},
		{"host", "", []edit{{orders, "POST /orders", "POST example.com/orders"}}, "[http-server-route] use the path /orders"},
		{"wrong method", "", []edit{{orders, "POST /orders", "PUT /orders"}}, `[http-server-route] start the pattern with "POST "`},
		{"missing method", "", []edit{{orders, "POST /orders", "/orders"}}, `[http-server-route] start the pattern with "POST "`},
		{"base path", "    base_path: /api/v1\n", []edit{{root, "/{$}", "/api/v1"}, {orders, "POST /", "POST /api/v1/"}, {item, "GET /", "GET /api/v1/"}}, ""},
		{"missing base path", "    base_path: /api\n", []edit{{root, "/{$}", "/api/{$}"}, {item, "GET /", "GET /api/"}}, "[http-server-route] use the path /api/orders"},
		{"dynamic pattern", "", []edit{{orders, "mux.HandleFunc(\"POST /orders\"", "pattern := \"POST /orders\"\n\tmux.HandleFunc(pattern"}}, "[http-server-route] use a constant pattern"},
		{"unregistered", "", []edit{{item, "mux.HandleFunc(\"GET /orders/{id}\", h.Get)", ""}}, "[http-server-route] register Get exactly once"},
		{"registered twice", "", []edit{{item, "h.Get)", "h.Get); mux.HandleFunc(\"GET /orders/{id}\", h.Get)"}}, "[http-server-route] register Get exactly once"},
		{"default mux", "", []edit{{item, "h.Get)", "h.Get); http.Handle(\"/x\", nil)"}}, "[http-server-route] register the route on the mux"},
		{"route outside Register", "", []edit{{item, "}\n\nfunc (h", "}\n\nfunc (h Handler) more(mux *http.ServeMux) { mux.Handle(\"/x\", nil) }\n\nfunc (h"}}, "[http-server-route] move the route to Register"},
		{"foreign handler", "", []edit{{item, "h.Get)", "h.Get); mux.Handle(\"GET /orders/{id}/x\", http.NotFoundHandler())"}}, "[http-server-route] register exactly one Handler method"},
		{"unwired child", "", []edit{{orders, "\th.item.Register(mux)\n", ""}}, "adapter/orders: [http-server-wiring] call Register of byid"},
		{"missing parent", "", []edit{{root, "", ""}, {"adapter/handler_get.go", "", ""}}, "[http-server-layout] add a package in adapter,"},
		{"package in role", "", []edit{{"adapter/orders/dto/x/x.go", "", "package x\n"}}, "[http-server-layout] move the package out of the dto directory"},
		{"package name", "", []edit{{"adapter/orders/dto/order.go", "package dto", "package ordersdto"}}, "[package-name] use package dto"},
		{"unknown method file", "", []edit{{"adapter/orders/byid/handler_fetch.go", "", "package byid\n\nfunc (Handler) Fetch() {}\n"}}, "[http-server-filename] name the file after an HTTP method"},
		{"other file", "", []edit{{"adapter/orders/byid/helpers.go", "", "package byid\n"}}, "[http-server-filename] use handler.go or handler_<operation>.go"},
		{"two operations", "", []edit{{"adapter/orders/byid/handler_get.go", "}\n", "}\n\nfunc (Handler) Put() {}\n"}}, "[http-server-operation] give the method its own file"},
		{"no operation", "", []edit{{"adapter/orders/byid/handler_put.go", "", "package byid\n"}}, "[http-server-operation] declare an exported Handler method"},
		{"operation signature", "", []edit{{"adapter/orders/byid/handler_get.go", "r *http.Request) {}", "r *http.Request) error { return nil }"}, {item, "h.Get)", "func(w http.ResponseWriter, r *http.Request) { h.Get(w, r) })"}}, "[http-server-operation] use the signature Get("},
		{"operation in main file", "", []edit{{item, "}\n\nfunc (h", "}\n\nfunc (Handler) Help() {}\n\nfunc (h"}}, "[http-server-declaration] move the exported method"},
		{"free function", "", []edit{{item, "}\n\nfunc (h", "}\n\nfunc help() {}\n\nfunc (h"}}, "[http-server-declaration] make the function a method of Handler"},
		{"init", "", []edit{{item, "}\n\nfunc (h", "}\n\nfunc init() {}\n\nfunc (h"}}, "[http-server-declaration]"},
		{"package variable", "", []edit{{item, "type Handler", "var count int\n\ntype Handler"}}, "[http-server-declaration] move the declaration"},
		{"other type", "", []edit{{item, "type Handler", "type page struct{}\n\ntype Handler"}}, "[http-server-declaration] declare only the Handler struct"},
		{"constructor result", "", []edit{{item, "NewHandler() Handler { return Handler{} }", "NewHandler() any { return nil }"}, {orders, "{byid.NewHandler()}", "{}"}}, "[http-server-declaration] return Handler or (Handler, error)"},
		{"dto variable", "", []edit{{"adapter/orders/dto/order.go", "type Order", "var Default Order\n\ntype Order"}}, "[http-server-dto]"},
		{"dto interface", "", []edit{{"adapter/orders/dto/order.go", "type Order", "type Any interface{}\n\ntype Order"}}, "[http-server-dto] define a concrete type"},
		{"middleware signature", "", []edit{{"adapter/middleware/log.go", "type key", "func Help() {}\n\ntype key"}}, "[http-server-middleware] export only"},
		{"middleware type", "", []edit{{"adapter/middleware/log.go", "type key", "type Key"}}, "[http-server-middleware] make the type unexported"},
	})
}

var commands = map[string]string{
	"go.mod":                            "module example.com/shop\n\ngo 1.27.1\n\nrequire github.com/spf13/cobra v1.0.0\n\nreplace github.com/spf13/cobra => ./cobra\n",
	"cobra/go.mod":                      "module github.com/spf13/cobra\n\ngo 1.27.1\n",
	"cobra/cobra.go":                    "package cobra\n\ntype Command struct {\n\tUse  string\n\tRun  func(*Command, []string)\n\tRunE func(*Command, []string) error\n}\n\nfunc (*Command) AddCommand(...*Command) {}\n\nfunc CheckErr(any) {}\n",
	"adapter/command.go":                "package adapter\n\nimport (\n\t\"example.com/shop/adapter/dryrun\"\n\t\"github.com/spf13/cobra\"\n)\n\nfunc NewCommand() *cobra.Command {\n\tcmd := &cobra.Command{Use: \"shop\"}\n\tcmd.AddCommand(dryrun.NewCommand())\n\treturn cmd\n}\n",
	"adapter/dryrun/command.go":         "package dryrun\n\nimport (\n\t\"example.com/shop/adapter/dryrun/import_\"\n\t\"github.com/spf13/cobra\"\n)\n\ntype Command struct{ limit int }\n\nfunc NewCommand() *cobra.Command {\n\tc := Command{}\n\tcmd := &cobra.Command{Use: \"dry-run [flags]\", RunE: c.run}\n\tcmd.AddCommand(import_.NewCommand())\n\treturn cmd\n}\n",
	"adapter/dryrun/command_run.go":     "package dryrun\n\nimport \"github.com/spf13/cobra\"\n\nfunc (c Command) run(*cobra.Command, []string) error { return nil }\n",
	"adapter/dryrun/import_/command.go": "package import_\n\nimport \"github.com/spf13/cobra\"\n\nfunc NewCommand() *cobra.Command { return &cobra.Command{Use: \"import\"} }\n",
}

func TestCobra(t *testing.T) {
	const parent, child = "adapter/dryrun/command.go", "adapter/dryrun/import_/command.go"
	testAdapter(t, "cobra", commands, []adapterCase{
		{"valid", "", nil, ""},
		{"depth at the limit", "    max_command_depth: 2\n", nil, ""},
		{"depth above the limit", "    max_command_depth: 1\n", nil, "[cobra-layout] nesting exceeds max_command_depth of 1"},
		{"wrong name", "", []edit{{child, "\"import\"", "\"load\""}}, "[cobra-use] name the command import after its directory, or move load"},
		{"missing name", "", []edit{{child, "Use: \"import\"", ""}}, "[cobra-use] set Use to a constant"},
		{"no command", "", []edit{{child, "return &cobra.Command{Use: \"import\"}", "return nil"}}, "[cobra-use] create exactly one cobra.Command"},
		{"two commands", "", []edit{{child, "return", "_ = cobra.Command{Use: \"import\"}; return"}}, "[cobra-use] create exactly one cobra.Command"},
		{"command outside constructor", "", []edit{{child, "{ return &cobra.Command{Use: \"import\"} }", "{ return Command{}.build() }\n\ntype Command struct{}\n\nfunc (Command) build() *cobra.Command { return &cobra.Command{Use: \"import\"} }"}}, "[cobra-use] create the cobra.Command in NewCommand"},
		{"run without error", "", []edit{{child, "\"import\"", "\"import\", Run: nil"}}, "[cobra-run] use RunE"},
		{"run assigned", "", []edit{{parent, "\treturn cmd", "\tcmd.Run = nil\n\treturn cmd"}}, "[cobra-run] use RunE"},
		{"exit", "", []edit{{"adapter/dryrun/command_run.go", "import \"github.com/spf13/cobra\"", "import (\n\t\"os\"\n\n\t\"github.com/spf13/cobra\"\n)"}, {"adapter/dryrun/command_run.go", "{ return nil }", "{ os.Exit(1); return nil }"}}, "[cobra-run] return an error instead of calling os.Exit"},
		{"fatal log", "", []edit{{"adapter/dryrun/command_run.go", "import \"github.com/spf13/cobra\"", "import (\n\t\"log\"\n\n\t\"github.com/spf13/cobra\"\n)"}, {"adapter/dryrun/command_run.go", "{ return nil }", "{ log.Fatalf(\"\"); return nil }"}}, "[cobra-run] return an error instead of calling log.Fatalf"},
		{"unwired child", "", []edit{{parent, "\tcmd.AddCommand(import_.NewCommand())\n", ""}, {parent, "\t\"example.com/shop/adapter/dryrun/import_\"\n", ""}}, "[cobra-wiring] call NewCommand of import_"},
		{"step name", "", []edit{{"adapter/dryrun/command_run.go", ") run(", ") execute("}, {parent, "c.run", "c.execute"}}, "[cobra-operation] declare an unexported Command method"},
		{"exported step", "", []edit{{"adapter/dryrun/command_run.go", ") run(", ") Run("}, {parent, "c.run", "c.Run"}}, "[cobra-operation] make the method unexported"},
		{"filename", "", []edit{{"adapter/dryrun/run.go", "", "package dryrun\n"}}, "[cobra-filename] use command.go or command_<step>.go"},
		{"constructor result", "", []edit{{child, "NewCommand() *cobra.Command { return", "NewCommand() any { return"}, {parent, "cmd.AddCommand(import_.NewCommand())", "_ = import_.NewCommand()"}}, "[cobra-declaration] return only *cobra.Command"},
	})
}

var clients = map[string]string{
	"go.mod":                                  "module example.com/shop\n\ngo 1.27.1\n",
	"adapter/billing/client.go":               "package billing\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/shop/adapter/billing/invoices\"\n)\n\ntype Client struct{ Invoices invoices.Client }\n\nfunc NewClient(http *http.Client) Client { return Client{invoices.NewClient(http)} }\n",
	"adapter/billing/invoices/client.go":      "package invoices\n\nimport \"net/http\"\n\ntype Client struct{ http *http.Client }\n\nfunc NewClient(http *http.Client) Client { return Client{http} }\n",
	"adapter/billing/invoices/client_post.go": "package invoices\n\nimport (\n\t\"context\"\n\t\"net/http\"\n)\n\nfunc (c Client) Post(ctx context.Context) error {\n\trequest, err := http.NewRequestWithContext(ctx, http.MethodPost, \"/\", nil)\n\tif err != nil {\n\t\treturn err\n\t}\n\t_, err = c.http.Do(request)\n\treturn err\n}\n",
	"adapter/billing/invoices/dto/invoice.go": "package dto\n\ntype Invoice struct{ ID string }\n",
}

func TestHTTPClient(t *testing.T) {
	const post = "adapter/billing/invoices/client_post.go"
	testAdapter(t, "http_client", clients, []adapterCase{
		{"valid", "", nil, ""},
		{"depth at the limit", "    max_resource_depth: 1\n", nil, ""},
		{"depth above the limit", "    max_resource_depth: 1\n", []edit{{"adapter/billing/invoices/lines/client.go", "", "package lines\n"}}, "[http-client-layout] nesting exceeds max_resource_depth of 1"},
		{"package in the root", "", []edit{{"adapter/client.go", "", "package adapter\n"}}, "[http-client-layout] move the package to a directory below adapter"},
		{"wrong constant", "", []edit{{post, "MethodPost", "MethodPut"}}, "[http-client-request] use the HTTP method that the file is named after"},
		{"wrong literal", "", []edit{{post, "http.MethodPost", "\"PUT\""}}, "[http-client-request] use the HTTP method that the file is named after"},
		{"right literal", "", []edit{{post, "http.MethodPost", "\"POST\""}}, ""},
		{"no context request", "", []edit{{post, "WithContext(ctx, ", "("}}, "[http-client-request] use http.NewRequestWithContext"},
		{"package shortcut", "", []edit{{post, "c.http.Do(request)", "http.Get(request.URL.Path)"}}, "[http-client-request] create the request"},
		{"client shortcut", "", []edit{{post, "c.http.Do(request)", "c.http.Get(request.URL.Path)"}}, "[http-client-request] create the request"},
		{"default client", "", []edit{{post, "c.http.Do", "http.DefaultClient.Do"}}, "[http-client-request] use the *http.Client passed"},
		{"operation without context", "", []edit{{post, "Post(ctx context.Context) error {", "Post() error {\n\tctx := context.Background()"}}, "[http-client-operation] accept a context.Context"},
		{"unknown method file", "", []edit{{"adapter/billing/client_list.go", "", "package billing\n\nimport \"context\"\n\nfunc (Client) List(context.Context) {}\n"}}, "[http-client-filename] name the file after an HTTP method"},
		{"unwired child", "", []edit{{"adapter/billing/client.go", "{invoices.NewClient(http)}", "{}"}}, "[http-client-wiring] call NewClient of invoices"},
		{"missing parent", "", []edit{{"adapter/billing/client.go", "", ""}}, "[http-client-layout] add a package in adapter/billing,"},
		{"dto variable", "", []edit{{"adapter/billing/invoices/dto/invoice.go", "type", "var X int\n\ntype"}}, "[http-client-dto]"},
	})
}

var tables = map[string]string{
	"go.mod":                   "module example.com/shop\n\ngo 1.27.1\n",
	"adapter/shop/database.go": "package shop\n\nimport (\n\t\"context\"\n\t\"database/sql\"\n\t\"embed\"\n\n\t\"example.com/shop/adapter/shop/orders\"\n)\n\n//go:embed migrations/*.sql\nvar migrations embed.FS\n\ntype Database struct {\n\tdb     *sql.DB\n\tOrders orders.Table\n}\n\nfunc NewDatabase(db *sql.DB) Database { return Database{db, orders.NewTable(db)} }\n\nfunc (d Database) Migrate(ctx context.Context) error {\n\tdata, err := migrations.ReadFile(\"migrations/0001_orders.sql\")\n\tif err != nil {\n\t\treturn err\n\t}\n\t_, err = d.db.ExecContext(ctx, string(data))\n\treturn err\n}\n",
	"adapter/shop/migrations/0001_orders.sql":  "CREATE TABLE orders (id TEXT);\n",
	"adapter/shop/orders/table.go":             "package orders\n\nimport (\n\t\"context\"\n\t\"database/sql\"\n)\n\ntype Queryer interface {\n\tQueryRowContext(context.Context, string, ...any) *sql.Row\n\tPrepareContext(context.Context, string) (*sql.Stmt, error)\n}\n\ntype Table struct{ db Queryer }\n\nfunc NewTable(db Queryer) Table { return Table{db} }\n",
	"adapter/shop/orders/table_find_by_id.go":  "package orders\n\nimport (\n\t\"context\"\n\t_ \"embed\"\n)\n\n//go:embed table_find_by_id.sql\nvar findByIDQuery string\n\nfunc (t Table) FindByID(ctx context.Context, id string) (string, error) {\n\tstmt, err := t.db.PrepareContext(ctx, findByIDQuery)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif _, err := stmt.ExecContext(ctx, id, id); err != nil {\n\t\treturn \"\", err\n\t}\n\terr = t.db.QueryRowContext(ctx, findByIDQuery, id).Scan(&id)\n\treturn id, err\n}\n",
	"adapter/shop/orders/table_find_by_id.sql": "SELECT id FROM orders WHERE id = ?;\n",
	"adapter/shop/orders/row/order.go":         "package row\n\ntype Order struct{ ID string }\n",
}

func TestSQL(t *testing.T) {
	const database, table, find = "adapter/shop/database.go", "adapter/shop/orders/table.go", "adapter/shop/orders/table_find_by_id.go"
	nested := []edit{
		{"adapter/shop/orders/lines/table.go", "", "package lines\n\ntype Table struct{}\n\nfunc NewTable() Table { return Table{} }\n"},
		{table, "{ return Table{db} }", "{ lines.NewTable(); return Table{db} }"},
		{table, "\"database/sql\"\n", "\"database/sql\"\n\n\t\"example.com/shop/adapter/shop/orders/lines\"\n"},
	}
	testAdapter(t, "sql", tables, []adapterCase{
		{"valid", "", nil, ""},
		{"depth above the default", "", nested, "[sql-layout] nesting exceeds max_table_depth of 1"},
		{"depth at the limit", "    max_table_depth: 2\n", nested, ""},
		{"unwired child", "    max_table_depth: 0\n", nested[:1], "adapter/shop/orders: [sql-wiring] call NewTable of lines"},
		{"dynamic query", "", []edit{{find, "QueryRowContext(ctx, findByIDQuery,", "QueryRowContext(ctx, findByIDQuery+\" LIMIT 1\","}}, "[sql-query] pass the variable"},
		{"literal query", "", []edit{{find, "PrepareContext(ctx, findByIDQuery)", "PrepareContext(ctx, \"SELECT 1\")"}}, "[sql-query] pass the variable"},
		{"shadowed query", "", []edit{{find, "\terr = t.db", "\tfindByIDQuery := id\n\terr = t.db"}}, "[sql-query] pass the variable"},
		{"missing context", "", []edit{{find, "stmt.ExecContext(ctx, id, id)", "stmt.Exec(id, id)"}}, "[sql-context] use ExecContext"},
		{"missing transaction context", "", []edit{{database, "\tdata, err", "\td.db.Begin()\n\tdata, err"}}, "[sql-context] use BeginTx"},
		{"other statement name", "", []edit{{find, "\n\nfunc", "\n\n//go:embed find.sql\nvar otherQuery string\n\nfunc"}, {"adapter/shop/orders/find.sql", "", "SELECT 1;\n"}}, "[sql-file] embed table_find_by_id.sql or table_find_by_id_<part>.sql"},
		{"statement in main file", "", []edit{{table, "type Table", "//go:embed table_all.sql\nvar allQuery string\n\ntype Table"}, {table, "\"database/sql\"\n", "\"database/sql\"\n\t_ \"embed\"\n"}, {"adapter/shop/orders/table_all.sql", "", "SELECT 1;\n"}}, "[sql-file] embed the statement in the operation file"},
		{"further statement", "", []edit{{find, "\n\nfunc", "\n\n//go:embed table_find_by_id_lines.sql\nvar linesQuery string\n\nfunc"}, {"adapter/shop/orders/table_find_by_id_lines.sql", "", "SELECT 1;\n"}}, ""},
		{"orphaned statement", "", []edit{{"adapter/shop/orders/table_old.sql", "", "SELECT 1;\n"}}, "table_old.sql: [sql-file] embed the file"},
		{"misplaced migrations", "", []edit{{"adapter/shop/orders/migrations/0001_x.sql", "", "SELECT 1;\n"}}, "[sql-file] embed the file"},
		{"operation without statement", "", []edit{{"adapter/shop/orders/table_count.go", "", "package orders\n\nfunc (Table) Count() {}\n"}}, "table_count.go: [sql-file] embed table_count.sql"},
		{"operation name", "", []edit{{find, "FindByID(", "Find("}}, "[sql-operation] give the method its own file"},
		{"migration name", "", []edit{{"adapter/shop/migrations/orders.sql", "", "SELECT 1;\n"}}, "[sql-migration] use a name like"},
		{"migration number", "", []edit{{"adapter/shop/migrations/0001_lines.sql", "", "SELECT 1;\n"}}, "[sql-migration] use another number"},
		{"migration width", "", []edit{{"adapter/shop/migrations/10_lines.sql", "", "SELECT 1;\n"}}, "[sql-migration] use 4 digits"},
		{"migration directions", "", []edit{{"adapter/shop/migrations/0002_lines.up.sql", "", "SELECT 1;\n"}, {"adapter/shop/migrations/0002_lines.down.sql", "", "SELECT 1;\n"}}, ""},
		{"row in database", "", []edit{{"adapter/shop/row/x.go", "", "package row\n"}}, "adapter/shop/row: [sql-row] move the package"},
		{"package variable", "", []edit{{table, "type Table", "var count int\n\ntype Table"}}, "[sql-declaration] move the declaration"},
		{"unchecked table", "    unchecked: [shop/old]\n", []edit{{"adapter/shop/old/old.go", "", "package old\n"}, {"adapter/shop/old/old.sql", "", "SELECT 1;\n"}}, ""},
	})
}

// Prevents adapter reports and options from drifting from the recognized source.
func TestAdapterCommands(t *testing.T) {
	for _, tc := range []struct {
		name, config string
		files        map[string]string
		args         []string
		code         int
		want         []string
	}{
		{"routes", "http_server: {path: adapter}", handlers, []string{"report", "http_server"}, 0, []string{"# HTTP server", "## /orders/{id}\n\n### route\n\n- [`GET /orders/{id}`](<adapter/orders/byid/handler_get.go#L5>)", "### dto", "### middleware"}},
		{"commands", "cobra: {path: adapter}", commands, []string{"report", "cobra"}, 0, []string{"## shop dry-run import\n", "[`shop dry-run [flags]`]", "  - [`run`](<adapter/dryrun/command_run.go#L5>)"}},
		{"requests", "http_client: {path: adapter}", clients, []string{"report", "http_client"}, 0, []string{"## billing/invoices\n\n### request\n\n- [`Post`]", "### dto"}},
		{"tables", "sql: {path: adapter}", tables, []string{"report", "sql"}, 0, []string{"## shop\n\n### database", "[`0001_orders.sql`](<adapter/shop/migrations/0001_orders.sql>)", "## shop/orders", "[`table_find_by_id.sql`](<adapter/shop/orders/table_find_by_id.sql>)", "### row"}},
		{"unchecked report", "http_server: {path: adapter, unchecked: [orders/dto]}", handlers, []string{"report", "http_server"}, 0, []string{"## orders/dto\n\n### unchecked\n\n- [`order.go`]"}},
		{"negative depth", "cobra: {path: adapter, max_command_depth: -1}", commands, []string{"check"}, 2, []string{"max_command_depth must be zero or greater"}},
		{"invalid base path", "http_server: {path: adapter, base_path: api}", handlers, []string{"check"}, 2, []string{"base_path must be a clean absolute path"}},
		{"default path", "sql: {}", tables, []string{"check"}, 2, []string{`layer directory "internal/infrastructure/sql" is missing`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := maps.Clone(tc.files)
			files["go-harness.yaml"] = "plugins: {" + tc.config + "}"
			var stdout, stderr bytes.Buffer
			code := runDefault(append(tc.args, "--root", fixture(t, files)), &stdout, &stderr)
			output := stdout.String() + stderr.String()
			for _, want := range tc.want {
				if code != tc.code || !strings.Contains(output, want) {
					t.Fatalf("exit %d, want %d and %q:\n%s", code, tc.code, want, output)
				}
			}
		})
	}
}
