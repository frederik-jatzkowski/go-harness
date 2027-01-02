package invoices

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"example.com/shop/internal/infrastructure/http/payments/invoices/dto"
)

// Post creates an invoice.
func (c Client) Post(ctx context.Context, input dto.CreateInvoice) (dto.Invoice, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return dto.Invoice{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base.JoinPath("invoices").String(), bytes.NewReader(body))
	if err != nil {
		return dto.Invoice{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return dto.Invoice{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return dto.Invoice{}, fmt.Errorf("create invoice: unexpected status %s", response.Status)
	}
	var invoice dto.Invoice
	return invoice, json.NewDecoder(response.Body).Decode(&invoice)
}
