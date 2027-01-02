// Package slicetree recognizes packages that nest as vertical slices.
package slicetree

import (
	"fmt"
)

// Service recognizes slice trees.
type Service struct{}

func NewService() Service { return Service{} }

// ValidateDepth rejects a negative depth limit.
func (Service) ValidateDepth(option string, depth int) error {
	if depth < 0 {
		return fmt.Errorf("%s must be zero or greater", option)
	}
	return nil
}
