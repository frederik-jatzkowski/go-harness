package harness

import (
	modelentity "github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	modelvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	reportdomain "github.com/frederik-jatzkowski/go-harness/internal/domain/report"
	reportvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/report/value"
)

func (App) BuildReport(architecture modelentity.Architecture, source modelvalue.Source, layer string, concepts []string, changedPaths func() (map[string]bool, error)) (reportvalue.Model, error) {
	if err := source.Validate(); err != nil {
		return reportvalue.Model{}, err
	}
	service := reportdomain.NewService()
	models := service.Build(architecture, source)
	var changed map[string]bool
	if changedPaths != nil {
		var err error
		changed, err = changedPaths()
		if err != nil {
			return reportvalue.Model{}, err
		}
	}
	return service.Select(models, reportvalue.Selection{Layer: layer, Concepts: concepts}, changed)
}
