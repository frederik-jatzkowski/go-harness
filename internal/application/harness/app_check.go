package harness

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
)

func (a App) Check(architecture modelentity.Architecture) []modelvalue.Diagnostic {
	return a.checks.Check(architecture)
}
