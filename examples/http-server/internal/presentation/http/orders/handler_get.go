package orders

import (
	"encoding/json"
	"net/http"

	"example.com/shop/internal/presentation/http/orders/dto"
)

// Get lists all orders.
func (h Handler) Get(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(dto.NewOrders(h.store.ListOrders()))
}
