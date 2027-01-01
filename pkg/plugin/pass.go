package plugin

import (
	"fmt"
	"go/token"
	"reflect"
)

// Pass gives a plugin access to the parsed module during one run.
type Pass struct {
	// Program is the whole module. Plugins share it and must not modify it.
	Program *Program

	plugin   string
	facts    map[reflect.Type]any
	findings []Finding
}

// NewPasses returns one pass for each named plugin. The passes share the program
// and exported values. go-harness creates the passes for a run; use NewPasses to
// test a plugin on its own.
func NewPasses(program *Program, plugins ...string) []*Pass {
	facts := map[reflect.Type]any{}
	var passes []*Pass
	for _, name := range plugins {
		passes = append(passes, &Pass{Program: program, plugin: name, facts: facts})
	}
	return passes
}

// Packages returns the checked packages that the plugin claimed.
func (p *Pass) Packages() []Package {
	var owned []Package
	for _, pkg := range p.Program.Packages {
		if pkg.Owner == p.plugin && pkg.Unchecked == "" {
			owned = append(owned, pkg)
		}
	}
	return owned
}

// Directories returns the checked directories that the plugin claimed, including
// those without Go files.
func (p *Pass) Directories() []string {
	var owned []string
	for _, dir := range p.Program.Directories {
		if dir.Owner == p.plugin && dir.Unchecked == "" {
			owned = append(owned, dir.Path)
		}
	}
	return owned
}

// Enums returns the enums declared in the plugin's checked packages.
func (p *Pass) Enums() []Enum {
	owned := map[string]bool{}
	for _, pkg := range p.Packages() {
		owned[pkg.Dir] = true
	}
	var enums []Enum
	for _, enum := range p.Program.Enums {
		if owned[enum.Dir] {
			enums = append(enums, enum)
		}
	}
	return enums
}

// UncheckedPackages returns the claimed packages that the plugin's own unchecked
// paths exempt.
func (p *Pass) UncheckedPackages() []Package {
	var exempt []Package
	for _, pkg := range p.Program.Packages {
		if pkg.Owner == p.plugin && pkg.Unchecked != "" {
			exempt = append(exempt, pkg)
		}
	}
	return exempt
}

// Report records a finding.
func (p *Pass) Report(findings ...Finding) { p.findings = append(p.findings, findings...) }

// Reportf records a finding at a position in the program.
func (p *Pass) Reportf(position token.Pos, rule, format string, args ...any) {
	p.Report(Finding{Position: p.Program.Positions.Position(position), Rule: rule, Message: fmt.Sprintf(format, args...)})
}

// Findings returns the findings recorded so far.
func (p *Pass) Findings() []Finding { return p.findings }

// Export shares a value with the other plugins. Call it in Recognize. Use a type
// defined by your plugin, because a run holds one value per type.
func Export[T any](pass *Pass, value T) { pass.facts[reflect.TypeFor[T]()] = value }

// Import returns a value shared by another plugin. Call it in Check or Report. It
// returns false if the plugin that exports T is not enabled.
func Import[T any](pass *Pass) (T, bool) {
	value, ok := pass.facts[reflect.TypeFor[T]()].(T)
	return value, ok
}
