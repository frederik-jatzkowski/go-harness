// Package lines accesses the order_lines table.
package lines

import (
	"context"
	"database/sql"
)

// Connection is a database or a transaction.
type Connection interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type Table struct {
	connection Connection
}

func NewTable(connection Connection) Table { return Table{connection: connection} }
