package slicetreeentity

import (
	"go/token"
	"path"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// WiringRule checks that a slice connects its direct children.
type WiringRule struct{ prefix, function string }

// NewWiringRule requires a reference to the named function of each child.
func NewWiringRule(prefix, function string) WiringRule {
	return WiringRule{prefix: prefix, function: function}
}

func (r WiringRule) Check(slice Slice) []plugin.Finding {
	var findings []plugin.Finding
	connected := slice.References(r.function)
	for _, child := range slice.Children() {
		if !connected[child.ImportPath] {
			findings = append(findings, plugin.Finding{Position: token.Position{Filename: slice.Package().Dir}, Rule: r.prefix + "-wiring", Message: "call " + r.function + " of " + path.Base(child.Dir)})
		}
	}
	return findings
}
