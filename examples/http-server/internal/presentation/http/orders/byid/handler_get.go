package byid

import (
	"encoding/json"
	"net/http"

	"example.com/shop/internal/presentation/http/orders/dto"
)

// Get shows one order.
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	order, err := h.store.ReadOrder(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(dto.NewOrder(order))
}
