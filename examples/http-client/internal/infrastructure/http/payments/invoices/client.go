// Package invoices calls /invoices.
package invoices

import (
	"net/http"
	"net/url"

	"example.com/shop/internal/infrastructure/http/payments/invoices/byid"
)

type Client struct {
	ByID byid.Client

	http *http.Client
	base *url.URL
}

func NewClient(http *http.Client, base *url.URL) Client {
	return Client{ByID: byid.NewClient(http, base), http: http, base: base}
}
