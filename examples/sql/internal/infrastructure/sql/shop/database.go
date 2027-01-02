// Package shop accesses the shop database.
package shop

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"example.com/shop/internal/infrastructure/sql/shop/orders"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Database struct {
	Orders orders.Table

	db *sql.DB
}

func NewDatabase(db *sql.DB) Database {
	return Database{Orders: orders.NewTable(db), db: db}
}

// Migrate creates the schema of an empty database. Use a migration tool to track
// applied versions in a real application.
func (d Database) Migrate(ctx context.Context) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	for _, file := range files {
		statement, err := migrations.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err := d.db.ExecContext(ctx, string(statement)); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}
