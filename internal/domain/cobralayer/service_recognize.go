package cobralayer

import (
	cobralayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/cobralayer/entity"
	cobralayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/cobralayer/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Recognize finds the command packages.
func (Service) Recognize(pass *plugin.Pass, options cobralayervalue.Options) (cobralayerentity.CobraLayer, []plugin.Finding) {
	commands, findings := slicetree.NewService().Recognize(pass, slicetreevalue.Layout{
		Root: options.Path, Rule: "cobra-layout", DepthOption: "max_command_depth", MaxDepth: options.MaxCommandDepth,
	})
	return cobralayerentity.NewCobraLayer(options.Path, commands, pass.UncheckedPackages()), findings
}
