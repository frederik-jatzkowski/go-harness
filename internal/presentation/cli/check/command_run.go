package check

import (
	"github.com/frederik-jatzkowski/go-harness/internal/application/harness"
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/session"
	"github.com/spf13/cobra"
)

func (c Command) run(command *cobra.Command, _ []string) error {
	settings, err := c.session.Settings()
	if err != nil {
		return err
	}
	app := harness.NewApp(settings.Plugins, settings.Unchecked)
	if _, err := c.session.Recognize(&app, false, command.ErrOrStderr()); err != nil {
		return err
	}
	return session.PrintFindings(command.ErrOrStderr(), app.Check())
}
