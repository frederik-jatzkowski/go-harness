# SQL example

A shop database accessed through `database/sql` and checked by the `sql` plugin. The test
uses SQLite with a driver that needs no C compiler.

```text
shop/                          database
  database.go                  NewDatabase and Migrate
  database_transaction.go
  migrations/0001_create_orders.sql
  orders/                      table
    table.go
    table_insert.go            with table_insert.sql
    table_find_by_id.go        with table_find_by_id.sql
    row/
    lines/                     table of order lines
      table_insert.go          with table_insert.sql
```

Each table declares the `Connection` interface that it needs. `*sql.DB` and `*sql.Tx` both
implement it, so `Transaction` can build the same tables on a transaction.

Run these commands from the root of the go-harness repository:

```sh
go tool go-harness --root examples/sql check
go tool go-harness --root examples/sql report sql
go -C examples/sql test ./...
```

In a checkout covered by a `go.work` file, set `GOWORK=off`. See the
[`sql` reference](../../docs/plugins/sql.md) for all rules.
