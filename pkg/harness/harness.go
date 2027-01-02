// Package harness runs the go-harness command line with a chosen set of plugins.
//
// A custom build needs only a main function:
//
//	func main() {
//		harness.Main(append(plugins.Default(), yourplugin.New())...)
//	}
package harness

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/frederik-jatzkowski/go-harness/internal/presentation/cli"
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/session"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Main runs the command line in os.Args and exits the process.
func Main(plugins ...plugin.Plugin) { os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr, plugins...)) }

// Run executes one command and returns its exit status: 0 for success, 1 for
// findings, and 2 if the command could not run.
func Run(args []string, stdout, stderr io.Writer, plugins ...plugin.Plugin) int {
	command := cli.NewCommand(plugins)
	command.SetArgs(args)
	command.SetOut(stdout)
	command.SetErr(stderr)
	if err := command.Execute(); err != nil {
		if errors.Is(err, session.ErrFindings) {
			return 1
		}
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}
