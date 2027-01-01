package harness

import (
	"fmt"
	"strings"

	application "github.com/frederik-jatzkowski/go-harness/internal/application/harness"
	"github.com/frederik-jatzkowski/go-harness/internal/application/harness/dto"
	"github.com/frederik-jatzkowski/go-harness/internal/infrastructure/git"
	"github.com/frederik-jatzkowski/go-harness/internal/presentation/report"
	"github.com/spf13/cobra"
)

func (r *runner) reportCommand() *cobra.Command {
	var concepts, base, linkPrefix string
	var diff bool
	command := &cobra.Command{
		Use: "report <plugin>", Short: "Print a plugin's view of the module as Markdown", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("base") && (!diff || base == "") {
				return fmt.Errorf("--base requires --diff and a nonempty commit")
			}
			request := dto.ReportRequest{Plugin: args[0]}
			if cmd.Flags().Changed("concepts") {
				request.Concepts = strings.Split(concepts, ",")
			}
			settings, err := r.settings()
			if err != nil {
				return err
			}
			app := application.NewApp(settings.Plugins, settings.Unchecked)
			if err := app.ValidateReport(request); err != nil {
				return err
			}
			program, err := r.recognize(&app, true, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			var changedPaths func() (map[string]bool, error)
			if diff {
				changedPaths = func() (map[string]bool, error) { return git.ChangedPaths(r.root, base) }
			}
			view, err := app.BuildReport(request, changedPaths)
			if err != nil {
				return err
			}
			return report.Render(cmd.OutOrStdout(), view, program, linkPrefix)
		},
	}
	command.Flags().StringVar(&concepts, "concepts", "", "comma-separated concepts in the selected report")
	command.Flags().BoolVar(&diff, "diff", false, "show report entries affected by working-tree changes")
	command.Flags().StringVar(&base, "base", "HEAD", "commit to compare with --diff")
	command.Flags().StringVar(&linkPrefix, "link-prefix", "", "prefix for source links (for example ../ when saving under docs/)")
	return command
}
