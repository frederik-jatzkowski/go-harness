// Package byid serves /orders/{id}.
package byid

import (
	"net/http"

	"example.com/shop/internal/presentation/http/orders/byid/lines"
	"example.com/shop/internal/store"
)

// Store is what this package and its children need.
type Store interface {
	lines.Store
	ReadOrder(id string) (store.Order, error)
}

type Handler struct {
	store Store
	lines lines.Handler
}

func NewHandler(store Store) Handler {
	return Handler{store: store, lines: lines.NewHandler(store)}
}

func (h Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/orders/{id}", h.Get)
	h.lines.Register(mux)
}
