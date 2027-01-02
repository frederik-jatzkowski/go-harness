// Package refunds calls /invoices/{id}/refunds.
package refunds

import (
	"net/http"
	"net/url"
)

type Client struct {
	http *http.Client
	base *url.URL
}

func NewClient(http *http.Client, base *url.URL) Client { return Client{http: http, base: base} }
