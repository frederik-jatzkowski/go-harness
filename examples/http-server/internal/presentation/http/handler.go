// Package http serves the shop API below /api/v1.
package http

import (
	"net/http"

	"example.com/shop/internal/presentation/http/orders"
	"example.com/shop/internal/store"
)

type Handler struct {
	orders orders.Handler
}

func NewHandler(store *store.Store) Handler {
	return Handler{orders: orders.NewHandler(store)}
}

func (h Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1", h.Get)
	h.orders.Register(mux)
}
