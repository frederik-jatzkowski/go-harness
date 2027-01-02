package shop_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"example.com/shop/internal/infrastructure/sql/shop"
	_ "modernc.org/sqlite"
)

func TestOrders(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "shop.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	database := shop.NewDatabase(db)
	if err := database.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}

	place := func(quantity int) (int64, error) {
		var id int64
		err := database.Transaction(t.Context(), func(tx shop.Database) error {
			var err error
			if id, err = tx.Orders.Insert(t.Context(), "Ada"); err != nil {
				return err
			}
			return tx.Orders.Lines.Insert(t.Context(), id, "tea", quantity)
		})
		return id, err
	}
	id, err := place(2)
	if err != nil {
		t.Fatal(err)
	}
	if order, err := database.Orders.FindByID(t.Context(), id); err != nil || order.Customer != "Ada" || order.Lines != 1 {
		t.Errorf("order %+v, error %v", order, err)
	}
	rejected, err := place(0)
	if err == nil {
		t.Fatal("want an error for a line without quantity")
	}
	if _, err := database.Orders.FindByID(t.Context(), rejected); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("want the order to be rolled back, got %v", err)
	}
}
