// Package harness runs the go-harness command line with a chosen set of plugins.
//
// A custom build needs only a main function:
//
//	func main() {
//		harness.Main(append(plugins.Default(), yourplugin.New())...)
//	}
package harness

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	application "github.com/frederik-jatzkowski/go-harness/internal/application/harness"
	"github.com/frederik-jatzkowski/go-harness/internal/infrastructure/config"
	"github.com/frederik-jatzkowski/go-harness/internal/infrastructure/source"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
	"github.com/spf13/cobra"
)

var errFindings = errors.New("findings")

// runner holds the global flags and the compiled-in plugins.
type runner struct {
	plugins              []plugin.Plugin
	root, filename, tags string
}

// Main runs the command line in os.Args and exits the process.
func Main(plugins ...plugin.Plugin) { os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr, plugins...)) }

// Run executes one command and returns its exit status: 0 for success, 1 for
// findings, and 2 if the command could not run.
func Run(args []string, stdout, stderr io.Writer, plugins ...plugin.Plugin) int {
	run := &runner{plugins: plugins}
	command := &cobra.Command{
		Use: "go-harness", Short: "Check or report a Go module's architecture",
		SilenceErrors: true, SilenceUsage: true,
	}
	command.SetArgs(args)
	command.SetOut(stdout)
	command.SetErr(stderr)
	command.PersistentFlags().StringVarP(&run.root, "root", "R", ".", "target Go module directory")
	command.PersistentFlags().StringVarP(&run.filename, "config", "c", "", "configuration file relative to the module root, or an absolute path")
	command.PersistentFlags().StringVarP(&run.tags, "tags", "t", "", "comma-separated or space-separated Go build tags for check and report")
	command.AddCommand(run.checkCommand(), run.reportCommand(), run.skillCommand())
	if err := command.Execute(); err != nil {
		if errors.Is(err, errFindings) {
			return 1
		}
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}

func (r *runner) checkCommand() *cobra.Command {
	return &cobra.Command{
		Use: "check", Short: "Check the module with the configured plugins", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			settings, err := r.settings()
			if err != nil {
				return err
			}
			app := application.NewApp(settings.Plugins, settings.Unchecked)
			if _, err := r.recognize(&app, false, cmd.ErrOrStderr()); err != nil {
				return err
			}
			return printFindings(cmd.ErrOrStderr(), app.Check())
		},
	}
}

// settings makes the root absolute and loads the configuration.
func (r *runner) settings() (config.Config, error) {
	root, err := filepath.Abs(r.root)
	if err != nil {
		return config.Config{}, err
	}
	r.root = root
	filename := cmp.Or(r.filename, "go-harness.yaml")
	if !filepath.IsAbs(filename) {
		filename = filepath.Join(root, filename)
	}
	settings, err := config.Load(root, filename, r.plugins)
	if err != nil {
		return config.Config{}, fmt.Errorf("config: %w", err)
	}
	return settings, nil
}

// recognize loads the source and prints recognition findings.
func (r *runner) recognize(app *application.App, withoutVCS bool, stderr io.Writer) (*plugin.Program, error) {
	program, err := source.Parse(r.root, r.tags, withoutVCS)
	if err != nil {
		return nil, fmt.Errorf("source: %w", err)
	}
	return program, printFindings(stderr, app.Recognize(program))
}

func printFindings(output io.Writer, findings []plugin.Finding) error {
	slices.SortStableFunc(findings, func(a, b plugin.Finding) int {
		return cmp.Or(cmp.Compare(a.Position.Filename, b.Position.Filename), cmp.Compare(a.Position.Line, b.Position.Line), cmp.Compare(a.Position.Column, b.Position.Column), cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.Message, b.Message))
	})
	for _, finding := range findings {
		fmt.Fprintln(output, finding)
	}
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}
