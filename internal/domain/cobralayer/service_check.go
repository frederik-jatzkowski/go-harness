package cobralayer

import (
	cobralayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/cobralayer/entity"
	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Check applies the rules to recognized commands.
func (Service) Check(layer cobralayerentity.CobraLayer) []plugin.Finding {
	var findings []plugin.Finding
	shape := slicetreeentity.NewSliceRule(slicetreevalue.Shape{
		Prefix: "cobra", Type: "Command", OptionalType: true, Steps: true, Result: "*github.com/spf13/cobra.Command",
	})
	wiring := slicetreeentity.NewWiringRule("cobra", "NewCommand")
	for _, command := range layer.Commands() {
		findings = append(findings, shape.Check(command)...)
		findings = append(findings, wiring.Check(command)...)
		findings = append(findings, cobralayerentity.CommandRule{}.Check(command)...)
	}
	return findings
}
