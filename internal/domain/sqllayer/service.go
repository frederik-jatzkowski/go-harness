// Package sqllayer covers database access with the standard library.
package sqllayer

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree"
	sqllayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/sqllayer/value"
)

// Service recognizes and checks databases and tables.
type Service struct{}

func NewService() Service { return Service{} }

// ValidateOptions rejects options that no source could satisfy.
func (Service) ValidateOptions(options sqllayervalue.Options) error {
	return slicetree.NewService().ValidateDepth("max_table_depth", options.MaxTableDepth)
}
