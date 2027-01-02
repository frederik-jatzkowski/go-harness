package refunds

import (
	"context"
	"fmt"
	"net/http"
)

// Post refunds an invoice.
func (c Client) Post(ctx context.Context, invoice string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base.JoinPath("invoices", invoice, "refunds").String(), nil)
	if err != nil {
		return err
	}
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("refund invoice %s: unexpected status %s", invoice, response.Status)
	}
	return nil
}
