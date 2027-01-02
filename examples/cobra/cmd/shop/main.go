// Command shop manages orders.
package main

import (
	"os"

	"example.com/shop/internal/presentation/cli"
)

func main() {
	if err := cli.NewCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
