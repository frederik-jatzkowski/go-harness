// Package orders accesses the orders table.
package orders

import (
	"context"
	"database/sql"

	"example.com/shop/internal/infrastructure/sql/shop/orders/lines"
)

// Connection is a database or a transaction.
type Connection interface {
	lines.Connection
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type Table struct {
	Lines lines.Table

	connection Connection
}

func NewTable(connection Connection) Table {
	return Table{Lines: lines.NewTable(connection), connection: connection}
}
