// Package cli is the command line of the shop.
package cli

import (
	"example.com/shop/internal/presentation/cli/orders"
	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	command := &cobra.Command{Use: "shop", Short: "Manage the shop", SilenceUsage: true}
	command.AddCommand(orders.NewCommand())
	return command
}
