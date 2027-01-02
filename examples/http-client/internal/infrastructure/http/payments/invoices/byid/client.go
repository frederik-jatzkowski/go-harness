// Package byid calls /invoices/{id}.
package byid

import (
	"net/http"
	"net/url"

	"example.com/shop/internal/infrastructure/http/payments/invoices/byid/refunds"
)

type Client struct {
	Refunds refunds.Client

	http *http.Client
	base *url.URL
}

func NewClient(http *http.Client, base *url.URL) Client {
	return Client{Refunds: refunds.NewClient(http, base), http: http, base: base}
}
