package shop

import (
	"context"

	"example.com/shop/internal/infrastructure/sql/shop/orders"
)

// Transaction runs work on tables that share one transaction. It commits if work
// returns nil.
func (d Database) Transaction(ctx context.Context, work func(Database) error) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // Has no effect after a commit.
	if err := work(Database{Orders: orders.NewTable(tx)}); err != nil {
		return err
	}
	return tx.Commit()
}
