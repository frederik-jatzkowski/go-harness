package harness

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

// Check runs the rules of every plugin.
func (a App) Check() []plugin.Finding {
	for i, item := range a.plugins {
		item.Instance.Check(a.passes[i])
	}
	return a.findings()
}
