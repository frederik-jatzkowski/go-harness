package valueruleentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/valuerule/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/shared"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
)

type Rule struct{ config valuerulevalue.Config }

func NewRule(config valuerulevalue.Config) Rule { return Rule{config: config} }
func (r Rule) Check(item modelentity.Value, module string) []modelvalue.Diagnostic {
	return shared.NewService().FieldVisibility(item.Declaration(), r.config.FieldVisibility, "value", module)
}
