// Package orders groups the commands for orders.
package orders

import (
	"example.com/shop/internal/presentation/cli/orders/dryrun"
	"example.com/shop/internal/presentation/cli/orders/import_"
	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	command := &cobra.Command{Use: "orders", Short: "Manage orders"}
	command.AddCommand(dryrun.NewCommand(), import_.NewCommand())
	return command
}
