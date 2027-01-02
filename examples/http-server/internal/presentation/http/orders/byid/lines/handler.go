// Package lines serves /orders/{id}/lines.
package lines

import (
	"net/http"

	"example.com/shop/internal/presentation/http/middleware"
	"example.com/shop/internal/store"
)

// Store is what this package needs.
type Store interface {
	AddLine(id string, line store.Line) error
}

type Handler struct {
	store Store
}

func NewHandler(store Store) Handler { return Handler{store: store} }

func (h Handler) Register(mux *http.ServeMux) {
	mux.Handle("POST /api/v1/orders/{id}/lines", middleware.RequireJSON(http.HandlerFunc(h.Post)))
}
