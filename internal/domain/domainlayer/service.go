package domainlayer

import (
	"fmt"

	domainlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/value"
)

// Service recognizes and checks a domain layer.
type Service struct{}

func NewService() Service { return Service{} }

// ValidateOptions rejects option values outside their allowed range.
func (Service) ValidateOptions(options domainlayervalue.Options) error {
	if options.MaxDomainDepth < 0 {
		return fmt.Errorf("max_domain_depth cannot be negative")
	}
	if options.Rules.MaxTypesPerFile < 0 {
		return fmt.Errorf("max_types_per_file cannot be negative")
	}
	for _, visibility := range []string{options.Rules.Entity.FieldVisibility, options.Rules.Value.FieldVisibility} {
		if visibility != "exported" && visibility != "unexported" {
			return fmt.Errorf("field_visibility must be exported or unexported")
		}
	}
	return nil
}
