package domainlayerentity

import (
	domainlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type EntityRule struct {
	config domainlayervalue.EntityOptions
}

func NewEntityRule(config domainlayervalue.EntityOptions) EntityRule {
	return EntityRule{config: config}
}
func (r EntityRule) Check(item Entity, module string) []plugin.Finding {
	return program.NewService().FieldVisibility(item.Declaration(), r.config.FieldVisibility, "entity", module)
}
