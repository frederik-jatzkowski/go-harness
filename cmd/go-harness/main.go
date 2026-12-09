package main

import (
	"cmp"
	"errors"
	"fmt"
	"github.com/frederik-jatzkowski/go-harness/internal/application/harness"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"github.com/frederik-jatzkowski/go-harness/internal/infrastructure/config"
	"github.com/frederik-jatzkowski/go-harness/internal/infrastructure/git"
	"github.com/frederik-jatzkowski/go-harness/internal/infrastructure/source"
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/report"
	"github.com/spf13/cobra"
	"io"
	"os"
	"path/filepath"
	"slices"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
func run(args []string, stdout, stderr io.Writer) int {
	var root, filename, tags string
	command := &cobra.Command{
		Use: "go-harness", Short: "Check or report a Go module's architecture",
		SilenceErrors: true, SilenceUsage: true,
	}
	command.SetArgs(args)
	command.SetOut(stdout)
	command.SetErr(stderr)
	command.PersistentFlags().StringVarP(&root, "root", "R", ".", "target Go module directory")
	command.PersistentFlags().StringVarP(&filename, "config", "c", "", "configuration file relative to the module root, or an absolute path")
	command.PersistentFlags().StringVarP(&tags, "tags", "t", "", "comma-separated or space-separated Go build tags for check and report")
	command.AddCommand(
		skillCommand(&root, &filename),
		&cobra.Command{Use: "check", Short: "Check architecture against the configured rules", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
			return execute(root, filename, tags, nil, cmd.OutOrStdout(), cmd.ErrOrStderr())
		}},
		reportCommand(&root, &filename, &tags),
	)
	if err := command.Execute(); err != nil {
		if errors.Is(err, errViolations) {
			return 1
		}
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}

var errViolations = errors.New("architecture violations")

func execute(root, filename, tags string, request *reportRequest, stdout, stderr io.Writer) error {
	root, filename, err := configPaths(root, filename)
	if err != nil {
		return err
	}
	layout, rules, _, err := config.Load(root, filename)
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	input, err := source.Parse(root, tags, request != nil)
	if err != nil {
		return fmt.Errorf("source: %w", err)
	}
	app := harness.NewApp(rules)
	architecture, diagnostics, err := app.Build(input, layout)
	if err != nil {
		return err
	}
	if len(diagnostics) > 0 {
		return printFindings(stderr, diagnostics)
	}
	if request != nil {
		var changedPaths func() (map[string]bool, error)
		if request.diff {
			changedPaths = func() (map[string]bool, error) { return git.ChangedPaths(root, request.base) }
		}
		view, err := app.BuildReport(architecture, input, request.selection.Layer, request.selection.Concepts, changedPaths)
		if err != nil {
			return err
		}
		return report.Render(stdout, view, request.linkPrefix)
	}
	return printFindings(stderr, app.Check(architecture))
}
func configPaths(root, filename string) (string, string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", "", err
	}
	if filename == "" {
		filename = "go-harness.yaml"
	}
	if !filepath.IsAbs(filename) {
		filename = filepath.Join(root, filename)
	}
	return root, filename, nil
}
func printFindings(output io.Writer, diagnostics []modelvalue.Diagnostic) error {
	slices.SortStableFunc(diagnostics, func(a, b modelvalue.Diagnostic) int {
		return cmp.Or(cmp.Compare(a.Position.Filename, b.Position.Filename), cmp.Compare(a.Position.Line, b.Position.Line), cmp.Compare(a.Position.Column, b.Position.Column), cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.Message, b.Message))
	})
	for _, diagnostic := range diagnostics {
		fmt.Fprintln(output, diagnostic)
	}
	if len(diagnostics) > 0 {
		return errViolations
	}
	return nil
}
