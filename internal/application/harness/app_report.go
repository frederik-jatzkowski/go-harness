package harness

import (
	"fmt"

	"github.com/frederik-jatzkowski/go-harness/internal/application/harness/dto"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// ValidateReport rejects a report request before the source is loaded.
func (a App) ValidateReport(request dto.ReportRequest) error {
	_, reporter, err := a.reporter(request.Plugin)
	if err != nil {
		return err
	}
	return a.report.ValidateConcepts(request.Plugin, request.Concepts, reporter.Concepts())
}

// BuildReport describes the module from the perspective of one plugin.
// changedPaths is nil for a full report.
func (a App) BuildReport(request dto.ReportRequest, changedPaths func() (map[string]bool, error)) (plugin.Report, error) {
	index, reporter, err := a.reporter(request.Plugin)
	if err != nil {
		return plugin.Report{}, err
	}
	report, err := reporter.Report(a.passes[index])
	if err != nil {
		return plugin.Report{}, err
	}
	report, err = a.report.Arrange(report, reporter.Concepts())
	if err != nil {
		return plugin.Report{}, err
	}
	var changed map[string]bool
	if changedPaths != nil {
		if changed, err = changedPaths(); err != nil {
			return plugin.Report{}, err
		}
	}
	return a.report.Select(report, request.Concepts, changed), nil
}

func (a App) reporter(name string) (int, plugin.Reporter, error) {
	for i, item := range a.plugins {
		if item.Name != name {
			continue
		}
		if reporter, ok := item.Instance.(plugin.Reporter); ok {
			return i, reporter, nil
		}
		return 0, nil, fmt.Errorf("plugin %q does not provide a report", name)
	}
	return 0, nil, fmt.Errorf("plugin %q is not enabled in the configuration", name)
}
