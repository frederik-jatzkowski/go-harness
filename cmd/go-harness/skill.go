package main

import (
	"fmt"
	"github.com/frederik-jatzkowski/go-harness/internal/infrastructure/config"
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/skill"
	"github.com/spf13/cobra"
)

func skillCommand(root, filename *string) *cobra.Command {
	command := &cobra.Command{Use: "skill", Short: "Work with architecture skills"}
	var name, purpose string
	generate := &cobra.Command{
		Use: "generate", Short: "Print a skill for the effective architecture config", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, filename, err := configPaths(*root, *filename)
			if err != nil {
				return err
			}
			layout, rules, permissions, err := config.Load(root, filename)
			if err != nil {
				return fmt.Errorf("config: %w", err)
			}
			return skill.Render(cmd.OutOrStdout(), name, purpose, layout, rules, permissions)
		},
	}
	generate.Flags().StringVar(&name, "name", "", "skill name in lowercase hyphenated form")
	generate.Flags().StringVar(&purpose, "use", "", "description of when agents should use the skill")
	generate.MarkFlagRequired("name")
	generate.MarkFlagRequired("use")
	command.AddCommand(generate)
	return command
}
