package orders

import (
	"context"
	_ "embed"
)

//go:embed table_insert.sql
var insertQuery string

// Insert stores an order and returns its ID.
func (t Table) Insert(ctx context.Context, customer string) (int64, error) {
	result, err := t.connection.ExecContext(ctx, insertQuery, customer)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
