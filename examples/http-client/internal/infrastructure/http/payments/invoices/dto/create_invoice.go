// Package dto contains the JSON bodies of /invoices.
package dto

type CreateInvoice struct {
	Cents int `json:"cents"`
}
