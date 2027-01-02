// Package httpserver covers packages that serve HTTP with the standard library.
package httpserver

import (
	"fmt"
	"path"
	"strings"

	httpservervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/httpserver/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree"
)

// Service recognizes and checks HTTP handlers.
type Service struct{}

func NewService() Service { return Service{} }

// ValidateOptions rejects options that no source could satisfy.
func (Service) ValidateOptions(options httpservervalue.Options) error {
	if !strings.HasPrefix(options.BasePath, "/") || path.Clean(options.BasePath) != options.BasePath || strings.ContainsAny(options.BasePath, "{} ") {
		return fmt.Errorf("base_path must be a clean absolute path without wildcards")
	}
	return slicetree.NewService().ValidateDepth("max_route_depth", options.MaxRouteDepth)
}
