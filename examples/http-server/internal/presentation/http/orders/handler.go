// Package orders serves /orders.
package orders

import (
	"net/http"

	"example.com/shop/internal/presentation/http/middleware"
	"example.com/shop/internal/presentation/http/orders/byid"
	"example.com/shop/internal/store"
)

// Store is what this package and its children need.
type Store interface {
	byid.Store
	ListOrders() []store.Order
	PlaceOrder(customer string) store.Order
}

type Handler struct {
	store Store
	byID  byid.Handler
}

func NewHandler(store Store) Handler {
	return Handler{store: store, byID: byid.NewHandler(store)}
}

func (h Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/orders", h.Get)
	mux.Handle("POST /api/v1/orders", middleware.RequireJSON(http.HandlerFunc(h.Post)))
	h.byID.Register(mux)
}
