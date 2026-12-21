package command

import (
	"fmt"
	"os"

	"github.com/nousefreak/projecthelper/internal/pkg/config"
	"github.com/nousefreak/projecthelper/internal/pkg/repo"
	"github.com/spf13/cobra"
)

func getListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:    "list_fzf",
		Short:  "List all repositories",
		Hidden: true,
		Run: func(cmd *cobra.Command, args []string) {
			baseDir := config.GetBaseDir()
			repos := repo.GetRepoPathsChan(baseDir, true)
			out := os.Stdout
			if os.Getenv("PROJECTHELPER_SHELL") == "1" {
				// The wrapper evaluates stdout as shell code. Keep raw paths out of it.
				out = os.Stderr
			}
			for repo := range repos {
				fmt.Fprintln(out, repo)
			}
		},
	}
	return cmd
}
