package anyentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
)

type Rule struct{}

func (Rule) Check(modelentity.Unchecked) []modelvalue.Diagnostic { return nil }
