// Package dto contains the JSON bodies of /orders/{id}/lines.
package dto

type Line struct {
	Product  string `json:"product"`
	Quantity int    `json:"quantity"`
}
