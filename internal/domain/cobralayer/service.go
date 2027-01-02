// Package cobralayer covers command-line interfaces built with cobra.
package cobralayer

import (
	cobralayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/cobralayer/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree"
)

// Service recognizes and checks commands.
type Service struct{}

func NewService() Service { return Service{} }

// ValidateOptions rejects options that no source could satisfy.
func (Service) ValidateOptions(options cobralayervalue.Options) error {
	return slicetree.NewService().ValidateDepth("max_command_depth", options.MaxCommandDepth)
}
