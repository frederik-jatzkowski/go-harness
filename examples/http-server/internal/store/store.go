// Package store keeps orders in memory. It stands in for an application layer.
package store

import (
	"errors"
	"strconv"
	"sync"
)

var ErrNotFound = errors.New("order not found")

type Order struct {
	ID       string
	Customer string
	Lines    []Line
}

type Line struct {
	Product  string
	Quantity int
}

type Store struct {
	mutex  sync.Mutex
	orders []Order
}

func New() *Store { return &Store{} }

func (s *Store) ListOrders() []Order {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return append([]Order(nil), s.orders...)
}

func (s *Store) PlaceOrder(customer string) Order {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	order := Order{ID: strconv.Itoa(len(s.orders) + 1), Customer: customer}
	s.orders = append(s.orders, order)
	return order
}

func (s *Store) ReadOrder(id string) (Order, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for _, order := range s.orders {
		if order.ID == id {
			return order, nil
		}
	}
	return Order{}, ErrNotFound
}

func (s *Store) AddLine(id string, line Line) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for i := range s.orders {
		if s.orders[i].ID == id {
			s.orders[i].Lines = append(s.orders[i].Lines, line)
			return nil
		}
	}
	return ErrNotFound
}
