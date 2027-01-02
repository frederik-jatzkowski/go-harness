package dryrun

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

func (c *Command) run(command *cobra.Command, args []string) error {
	if c.quantity < 1 {
		return errors.New("quantity must be positive")
	}
	_, err := fmt.Fprintf(command.OutOrStdout(), "would order %d x %s\n", c.quantity, args[0])
	return err
}
