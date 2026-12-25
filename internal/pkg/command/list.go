package command

import (
	"context"
	"fmt"
	"os"
	"time"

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
			out := os.Stdout
			if os.Getenv("PROJECTHELPER_SHELL") == "1" {
				// The wrapper evaluates stdout as shell code. Keep raw paths out of it.
				out = os.Stderr
			}
			listRepos(cmd.Context(), baseDir, out)
		},
	}
	return cmd
}

// listRepos prints repositories until the scan completes or the reader of out
// goes away. Without that check, a scan that finds nothing new would keep
// running after fzf is closed, as only a write notices the broken pipe.
func listRepos(ctx context.Context, baseDir string, out *os.File) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	repos := repo.GetRepoPathsChan(ctx, baseDir, true)
	for {
		select {
		case path, ok := <-repos:
			if !ok {
				return
			}
			if _, err := fmt.Fprintln(out, path); err != nil {
				return
			}
		case <-ticker.C:
			if readerGone(out) {
				return
			}
		}
	}
}
