# sql

The `sql` plugin organizes database access built with `database/sql`. Each table has a package,
and each operation has a Go file and an embedded `.sql` file.

The repository contains a [runnable example](https://github.com/frederik-jatzkowski/go-harness/tree/main/examples/sql).

```yaml
plugins:
  sql:
    path: internal/infrastructure/sql
    max_table_depth: 2
```

## Layout

The first directory names the database, and the directories below it name tables.

```text
internal/infrastructure/sql/
  shop/
    database.go            Database, NewDatabase
    migrations/
      0001_create_orders.sql
    orders/
      table.go             Table, NewTable
      table_find_by_id.go
      table_find_by_id.sql
      row/
```

Each database and table calls `NewTable` of its direct child tables. A table directly in its
database has depth 1, and `row` does not count. By default, tables do not nest. Set
`max_table_depth: 2` to put a dependent table in the directory of its owner.

## Conventions

### Files and types

- **Main files:** `database.go` contains the `Database` struct and `NewDatabase`. `table.go`
  contains the `Table` struct and `NewTable`. Both can declare interfaces for dependencies.
  Constructors return the struct, optionally with an `error`.
- **Operations:** helpers are unexported methods of the main type.
- **Names:** the package is named after its directory. If the name is a Go keyword or `row`,
  append an underscore, as in `import_`.
- **No package state:** constants, variables, and `init` functions are not allowed, except for
  embedded files.

### Statements and migrations

- Each `table_<operation>.go` exports one method, such as `FindByID` in
  `table_find_by_id.go`, and embeds the statement with the same name. Name further statements
  `table_find_by_id_<part>.sql`.
- Only these embedded variables can be passed as statements. This rules out SQL that is put
  together from strings, so write optional filters in SQL.
- Use the methods that accept a context, such as `QueryContext`.
- Every `.sql` file is a migration or belongs to an operation.
- Migrations have unique numbers with the same number of digits. The endings `.up.sql` and
  `.down.sql` are supported. go-harness does not expect a specific migration tool.
- `row` contains concrete types and functions that convert them.
- `database.go` can export further methods, and can run migrations that it reads at run time.

To share operations between a connection and a transaction, accept an interface that both
`*sql.DB` and `*sql.Tx` implement. The [example](https://github.com/frederik-jatzkowski/go-harness/tree/main/examples/sql)
shows this.

```go
//go:embed table_insert.sql
var insertQuery string

func (t Table) Insert(ctx context.Context, customer string) error {
	_, err := t.connection.ExecContext(ctx, insertQuery, customer)
	return err
}
```

go-harness does not parse SQL, so it cannot tell whether a statement uses the table of
another slice. By default, tables do not nest. Set `max_table_depth: 2` to put a dependent
table in the directory of its owner.

## Options

| Key | Default | Effect |
|---|---|---|
| `path` | `internal/infrastructure/sql` | Directory that contains one directory per database. |
| `unchecked` | none | [Paths](../config.md#unchecked-paths) below `path` that are exempt from the rules. |
| `max_table_depth` | `1` | Maximum nesting of tables. Use `0` for no limit. |

## Rules

| Rule | How to fix it |
|---|---|
| `sql-layout` | Put packages in a directory per database, add a package to every directory above a table, keep `row` free of other packages, and stay within `max_table_depth`. |
| `sql-filename` | Use `database.go` or `database_<operation>.go` for a database, and `table.go` or `table_<operation>.go` for a table. |
| `sql-declaration` | Keep only the main type, its constructor, its methods, interfaces for dependencies, and embedded files. Put exported methods of `Table` in their own file. |
| `sql-operation` | Export exactly one method with the name of the file. |
| `sql-wiring` | Call `NewTable` of the child named in the message. |
| `sql-query` | Pass the variable of an embedded `.sql` file. |
| `sql-context` | Use the method named in the message, which accepts a context. |
| `sql-file` | Embed the statement in the operation with the same name, or remove the file. |
| `sql-migration` | Use a unique number with as many digits as the other migrations. |
| `sql-row` | Use concrete types, enums, and functions, and put `row` in the directory of a table. |

## Report

```sh
go tool go-harness report sql
```

The report has one section per database, with its methods and migrations, and one per table,
with its operations, their statements, and links to rows.

Concepts for `--concepts`: `database`, `migration`, `table`, `row`, `unchecked`.

## Skill permissions

Set these keys under `permissions` in the plugin's block to `free`, `confirm`, or `avoid`. See
[Skill permissions](../config.md#skill-permissions) for their meaning.
`migration_existence` and `migration_definition` default to `avoid`, so agents add or change
migrations only when you explicitly ask. The other keys have no default.

| Key | Governs whether an agent may |
|---|---|
| `database_existence` | introduce or remove databases |
| `database_definition` | change Database fields, constructors, or transaction handling |
| `table_existence` | introduce or remove table packages |
| `table_definition` | change Table fields, dependencies, or constructors |
| `query_existence` | introduce or remove table operations and their statements |
| `query_definition` | change SQL statements or the signatures of table operations |
| `row_existence` | introduce or remove row types |
| `row_definition` | change row types or their conversions |
| `migration_existence` | add migrations |
| `migration_definition` | change, renumber, or remove existing migrations |

## Limits

- go-harness does not parse SQL, so it cannot tell whether a statement uses the table of another
  slice.
- Native APIs of drivers, such as pgx, are not recognized.
- Other packages can still use `database/sql` directly.
