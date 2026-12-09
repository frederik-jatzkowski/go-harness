package main

import (
	"fmt"

	reportdomain "github.com/frederik-jatzkowski/go-harness/internal/domain/report"
	reportvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/report/value"
	"github.com/spf13/cobra"
)

type reportRequest struct {
	selection        reportvalue.Selection
	diff             bool
	base, linkPrefix string
}

func reportCommand(root, filename, tags *string) *cobra.Command {
	var request reportRequest
	var concepts string
	command := &cobra.Command{
		Use:   "report <layer>",
		Short: "Print one derived architecture layer as Markdown",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			selection, err := reportdomain.NewService().ParseSelection(args[0], concepts, cmd.Flags().Changed("concepts"))
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("base") && (!request.diff || request.base == "") {
				return fmt.Errorf("--base requires --diff and a nonempty commit")
			}
			request.selection = selection
			return execute(*root, *filename, *tags, &request, cmd.OutOrStdout(), cmd.ErrOrStderr())
		},
	}
	command.Flags().StringVar(&concepts, "concepts", "", "comma-separated concepts in the selected layer")
	command.Flags().BoolVar(&request.diff, "diff", false, "show report entries affected by working-tree changes")
	command.Flags().StringVar(&request.base, "base", "HEAD", "commit to compare with --diff")
	command.Flags().StringVar(&request.linkPrefix, "link-prefix", "", "prefix for source links (for example ../ when saving under docs/)")
	return command
}
