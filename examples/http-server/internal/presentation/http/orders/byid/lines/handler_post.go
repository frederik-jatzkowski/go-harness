package lines

import (
	"encoding/json"
	"net/http"

	"example.com/shop/internal/presentation/http/orders/byid/lines/dto"
	"example.com/shop/internal/store"
)

// Post adds a line to an order.
func (h Handler) Post(w http.ResponseWriter, r *http.Request) {
	var line dto.Line
	if err := json.NewDecoder(r.Body).Decode(&line); err != nil || line.Product == "" || line.Quantity < 1 {
		http.Error(w, "name a product and a positive quantity", http.StatusBadRequest)
		return
	}
	if err := h.store.AddLine(r.PathValue("id"), store.Line{Product: line.Product, Quantity: line.Quantity}); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
