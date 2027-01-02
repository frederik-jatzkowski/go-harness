// Package httpclient covers packages that call HTTP APIs with the standard library.
package httpclient

import (
	httpclientvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/httpclient/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree"
)

// Service recognizes and checks HTTP clients.
type Service struct{}

func NewService() Service { return Service{} }

// ValidateOptions rejects options that no source could satisfy.
func (Service) ValidateOptions(options httpclientvalue.Options) error {
	return slicetree.NewService().ValidateDepth("max_resource_depth", options.MaxResourceDepth)
}
