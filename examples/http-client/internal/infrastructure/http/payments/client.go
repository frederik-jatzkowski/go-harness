// Package payments calls the payments API.
package payments

import (
	"net/http"
	"net/url"

	"example.com/shop/internal/infrastructure/http/payments/invoices"
)

type Client struct {
	Invoices invoices.Client
}

func NewClient(http *http.Client, base *url.URL) Client {
	return Client{Invoices: invoices.NewClient(http, base)}
}
