// Package skill groups the commands for agent skills.
package skill

import (
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/cli/skill/generate"
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/session"
	"github.com/spf13/cobra"
)

func NewCommand(session *session.Session) *cobra.Command {
	command := &cobra.Command{Use: "skill", Short: "Work with architecture skills"}
	command.AddCommand(generate.NewCommand(session))
	return command
}
