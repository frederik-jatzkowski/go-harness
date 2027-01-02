// Package report prints a plugin's view of a module.
package report

import (
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/session"
	"github.com/spf13/cobra"
)

type Command struct {
	session                    *session.Session
	concepts, base, linkPrefix string
	diff                       bool
}

func NewCommand(session *session.Session) *cobra.Command {
	c := &Command{session: session}
	command := &cobra.Command{Use: "report <plugin>", Short: "Print a plugin's view of the module as Markdown", Args: cobra.ExactArgs(1), RunE: c.run}
	command.Flags().StringVar(&c.concepts, "concepts", "", "comma-separated concepts in the selected report")
	command.Flags().BoolVar(&c.diff, "diff", false, "show report entries affected by working-tree changes")
	command.Flags().StringVar(&c.base, "base", "HEAD", "commit to compare with --diff")
	command.Flags().StringVar(&c.linkPrefix, "link-prefix", "", "prefix for source links (for example ../ when saving under docs/)")
	return command
}
