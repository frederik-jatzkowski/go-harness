package orders

import (
	"encoding/json"
	"net/http"

	"example.com/shop/internal/presentation/http/orders/dto"
)

// Post places an order.
func (h Handler) Post(w http.ResponseWriter, r *http.Request) {
	var request dto.PlaceOrder
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Customer == "" {
		http.Error(w, "name a customer", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(dto.NewOrder(h.store.PlaceOrder(request.Customer)))
}
