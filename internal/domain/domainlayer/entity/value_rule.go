package domainlayerentity

import (
	domainlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type ValueRule struct{ config domainlayervalue.ValueOptions }

func NewValueRule(config domainlayervalue.ValueOptions) ValueRule { return ValueRule{config: config} }
func (r ValueRule) Check(item Value, module string) []plugin.Finding {
	return program.NewService().FieldVisibility(item.Declaration(), r.config.FieldVisibility, "value", module)
}
