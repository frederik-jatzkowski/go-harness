package orders

import (
	"context"
	_ "embed"

	"example.com/shop/internal/infrastructure/sql/shop/orders/row"
)

//go:embed table_find_by_id.sql
var findByIDQuery string

// FindByID returns an order with its number of lines. The error is sql.ErrNoRows if
// the order does not exist.
func (t Table) FindByID(ctx context.Context, id int64) (row.Order, error) {
	var order row.Order
	err := t.connection.QueryRowContext(ctx, findByIDQuery, id).Scan(&order.ID, &order.Customer, &order.Lines)
	return order, err
}
