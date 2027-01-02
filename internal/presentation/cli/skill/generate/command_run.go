package generate

import (
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/skill"
	"github.com/spf13/cobra"
)

func (c *Command) run(*cobra.Command, []string) error {
	settings, err := c.session.Settings()
	if err != nil {
		return err
	}
	files, err := skill.Render(c.name, c.purpose, settings)
	if err != nil {
		return err
	}
	return skill.Write(c.session.Path(c.output), files)
}
