package report

import (
	"errors"
	"strings"

	"github.com/frederik-jatzkowski/go-harness/internal/application/harness"
	"github.com/frederik-jatzkowski/go-harness/internal/application/harness/dto"
	"github.com/frederik-jatzkowski/go-harness/internal/infrastructure/git"
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/report"
	"github.com/spf13/cobra"
)

func (c *Command) run(command *cobra.Command, args []string) error {
	if command.Flags().Changed("base") && (!c.diff || c.base == "") {
		return errors.New("--base requires --diff and a nonempty commit")
	}
	request := dto.ReportRequest{Plugin: args[0]}
	if command.Flags().Changed("concepts") {
		request.Concepts = strings.Split(c.concepts, ",")
	}
	settings, err := c.session.Settings()
	if err != nil {
		return err
	}
	app := harness.NewApp(settings.Plugins, settings.Unchecked)
	if err := app.ValidateReport(request); err != nil {
		return err
	}
	program, err := c.session.Recognize(&app, true, command.ErrOrStderr())
	if err != nil {
		return err
	}
	var changedPaths func() (map[string]bool, error)
	if c.diff {
		changedPaths = func() (map[string]bool, error) { return git.ChangedPaths(c.session.Root, c.base) }
	}
	view, err := app.BuildReport(request, changedPaths)
	if err != nil {
		return err
	}
	return report.Render(command.OutOrStdout(), view, program, c.linkPrefix)
}
