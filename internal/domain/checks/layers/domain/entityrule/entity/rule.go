package entityruleentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/entityrule/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/shared"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
)

type Rule struct{ config entityrulevalue.Config }

func NewRule(config entityrulevalue.Config) Rule { return Rule{config: config} }
func (r Rule) Check(item modelentity.Entity, module string) []modelvalue.Diagnostic {
	return shared.NewService().FieldVisibility(item.Declaration(), r.config.FieldVisibility, "entity", module)
}
