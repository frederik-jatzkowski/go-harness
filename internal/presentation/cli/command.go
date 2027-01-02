// Package cli is the go-harness command line.
package cli

import (
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/cli/check"
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/cli/report"
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/cli/skill"
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/session"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
	"github.com/spf13/cobra"
)

func NewCommand(plugins []plugin.Plugin) *cobra.Command {
	current := session.New(plugins)
	command := &cobra.Command{
		Use: "go-harness", Short: "Check or report a Go module's architecture",
		SilenceErrors: true, SilenceUsage: true,
	}
	command.PersistentFlags().StringVarP(&current.Root, "root", "R", ".", "target Go module directory")
	command.PersistentFlags().StringVarP(&current.Filename, "config", "c", "", "configuration file relative to the module root, or an absolute path")
	command.PersistentFlags().StringVarP(&current.Tags, "tags", "t", "", "comma-separated or space-separated Go build tags for check and report")
	command.AddCommand(check.NewCommand(current), report.NewCommand(current), skill.NewCommand(current))
	return command
}
