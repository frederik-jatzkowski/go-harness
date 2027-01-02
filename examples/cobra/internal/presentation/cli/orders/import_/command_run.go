package import_

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (c Command) run(command *cobra.Command, _ []string) error {
	products, err := c.parse(command.InOrStdin())
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(command.OutOrStdout(), "imported %d orders\n", len(products))
	return err
}
