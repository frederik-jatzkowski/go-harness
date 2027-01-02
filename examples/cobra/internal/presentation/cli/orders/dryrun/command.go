// Package dryrun checks an order without placing it.
package dryrun

import "github.com/spf13/cobra"

type Command struct {
	quantity int
}

func NewCommand() *cobra.Command {
	c := &Command{}
	command := &cobra.Command{
		Use:   "dry-run <product>",
		Short: "Check an order without placing it",
		Args:  cobra.ExactArgs(1),
		RunE:  c.run,
	}
	command.Flags().IntVar(&c.quantity, "quantity", 1, "number of items")
	return command
}
