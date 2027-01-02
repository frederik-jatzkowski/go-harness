// Package dto contains the JSON bodies of /orders.
package dto

import "example.com/shop/internal/store"

type Order struct {
	ID       string `json:"id"`
	Customer string `json:"customer"`
	Lines    int    `json:"lines"`
}

func NewOrder(order store.Order) Order {
	return Order{ID: order.ID, Customer: order.Customer, Lines: len(order.Lines)}
}

func NewOrders(orders []store.Order) []Order {
	result := make([]Order, 0, len(orders))
	for _, order := range orders {
		result = append(result, NewOrder(order))
	}
	return result
}
