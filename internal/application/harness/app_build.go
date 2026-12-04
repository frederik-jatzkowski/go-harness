package harness

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
)

func (a App) Build(source modelvalue.Source, layout modelvalue.Layout) (modelentity.Architecture, []modelvalue.Diagnostic, error) {
	if err := source.Validate(); err != nil {
		return modelentity.Architecture{}, nil, err
	}
	if err := layout.Validate(); err != nil {
		return modelentity.Architecture{}, nil, err
	}
	architecture, findings := a.model.Build(source, layout)
	return architecture, findings, nil
}
