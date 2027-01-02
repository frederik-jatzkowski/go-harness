// Package check runs the configured plugins on a module.
package check

import (
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/session"
	"github.com/spf13/cobra"
)

type Command struct {
	session *session.Session
}

func NewCommand(session *session.Session) *cobra.Command {
	c := Command{session: session}
	return &cobra.Command{Use: "check", Short: "Check the module with the configured plugins", Args: cobra.NoArgs, RunE: c.run}
}
