package harness

import (
	"path/filepath"

	"github.com/frederik-jatzkowski/go-harness/internal/presentation/skill"
	"github.com/spf13/cobra"
)

func (r *runner) skillCommand() *cobra.Command {
	command := &cobra.Command{Use: "skill", Short: "Work with architecture skills"}
	var name, purpose, output string
	generate := &cobra.Command{
		Use: "generate", Short: "Write a skill for the configured plugins", Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			settings, err := r.settings()
			if err != nil {
				return err
			}
			files, err := skill.Render(name, purpose, settings)
			if err != nil {
				return err
			}
			directory := output
			if !filepath.IsAbs(directory) {
				directory = filepath.Join(r.root, directory)
			}
			return skill.Write(directory, files)
		},
	}
	generate.Flags().StringVar(&name, "name", "", "skill name in lowercase hyphenated form")
	generate.Flags().StringVar(&purpose, "use", "", "description of when agents should use the skill")
	generate.Flags().StringVarP(&output, "output", "o", "", "skill directory relative to the module root, or an absolute path")
	for _, flag := range []string{"name", "use", "output"} {
		generate.MarkFlagRequired(flag)
	}
	command.AddCommand(generate)
	return command
}
