// Package generate writes an agent skill for the configured plugins.
package generate

import (
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/session"
	"github.com/spf13/cobra"
)

type Command struct {
	session               *session.Session
	name, purpose, output string
}

func NewCommand(session *session.Session) *cobra.Command {
	c := &Command{session: session}
	command := &cobra.Command{Use: "generate", Short: "Write a skill for the configured plugins", Args: cobra.NoArgs, RunE: c.run}
	command.Flags().StringVar(&c.name, "name", "", "skill name in lowercase hyphenated form")
	command.Flags().StringVar(&c.purpose, "use", "", "description of when agents should use the skill")
	command.Flags().StringVarP(&c.output, "output", "o", "", "skill directory relative to the module root, or an absolute path")
	for _, flag := range []string{"name", "use", "output"} {
		command.MarkFlagRequired(flag)
	}
	return command
}
