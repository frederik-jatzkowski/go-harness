package orders

import "net/http"

// Service implements order operations.
type Service struct{}

// Accepted returns the status of an accepted order.
func (Service) Accepted() int { return http.StatusAccepted }
