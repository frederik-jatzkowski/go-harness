package harness

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

// Recognize assigns packages to plugins and lets each plugin interpret them. Check
// or report the program only if there are no findings.
func (a *App) Recognize(source *plugin.Program) []plugin.Finding {
	var names []string
	claims := map[string][]plugin.Claim{}
	for _, item := range a.plugins {
		names = append(names, item.Name)
		if len(item.Claims) > 0 {
			claims[item.Name] = item.Claims
		}
	}
	a.passes = plugin.NewPasses(source, names...)
	source.Enums = a.program.RecognizeEnums(source)
	findings := a.program.Assign(source, claims, a.unchecked)
	for i, item := range a.plugins {
		if recognizer, ok := item.Instance.(plugin.Recognizer); ok {
			recognizer.Recognize(a.passes[i])
		}
	}
	return append(findings, a.findings()...)
}
