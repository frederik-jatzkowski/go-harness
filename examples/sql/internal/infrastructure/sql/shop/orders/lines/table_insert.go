package lines

import (
	"context"
	_ "embed"
)

//go:embed table_insert.sql
var insertQuery string

// Insert adds a line to an order.
func (t Table) Insert(ctx context.Context, order int64, product string, quantity int) error {
	_, err := t.connection.ExecContext(ctx, insertQuery, order, product, quantity)
	return err
}
