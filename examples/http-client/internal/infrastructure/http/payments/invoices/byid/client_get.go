package byid

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"example.com/shop/internal/infrastructure/http/payments/invoices/dto"
)

// Get reads an invoice.
func (c Client) Get(ctx context.Context, id string) (dto.Invoice, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base.JoinPath("invoices", id).String(), nil)
	if err != nil {
		return dto.Invoice{}, err
	}
	response, err := c.http.Do(request)
	if err != nil {
		return dto.Invoice{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return dto.Invoice{}, fmt.Errorf("read invoice %s: unexpected status %s", id, response.Status)
	}
	var invoice dto.Invoice
	return invoice, json.NewDecoder(response.Body).Decode(&invoice)
}
