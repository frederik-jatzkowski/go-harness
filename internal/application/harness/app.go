package harness

import (
	"github.com/frederik-jatzkowski/go-harness/internal/application/harness/dto"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/report"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// App runs the enabled plugins on one program.
type App struct {
	program   program.Service
	report    report.Service
	plugins   []dto.Plugin
	passes    []*plugin.Pass
	unchecked []string
}

// NewApp returns an App for a single run.
func NewApp(plugins []dto.Plugin, unchecked []string) App {
	return App{program: program.NewService(), report: report.NewService(), plugins: plugins, unchecked: unchecked}
}

func (a App) findings() []plugin.Finding {
	var findings []plugin.Finding
	for _, pass := range a.passes {
		findings = append(findings, pass.Findings()...)
	}
	return findings
}
