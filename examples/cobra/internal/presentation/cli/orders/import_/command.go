// Package import_ imports orders. The underscore avoids the Go keyword.
package import_

import "github.com/spf13/cobra"

type Command struct{}

func NewCommand() *cobra.Command {
	return &cobra.Command{Use: "import", Short: "Import one product per line from standard input", Args: cobra.NoArgs, RunE: Command{}.run}
}
