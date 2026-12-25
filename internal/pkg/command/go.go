package command

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/ktr0731/go-fuzzyfinder"
	"github.com/nousefreak/projecthelper/internal/pkg/config"
	"github.com/nousefreak/projecthelper/internal/pkg/repo"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

func getGoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "go [search]",
		Aliases: []string{"cd"},
		Short:   "Fuzzyfind a project and jump to it",
		Run: func(cmd *cobra.Command, args []string) {
			path, err := findPath(strings.Join(args, " "))
			switch err {
			case nil:
				logrus.Infof("Jumping to %s", path)
				fmt.Fprintf(CmdOutput, "cd -- %s\n", shellArg(path))
			case fuzzyfinder.ErrAbort:
				logrus.Fatal("aborted")
			default:
				logrus.Fatal(fmt.Errorf("failed to find repo: %w", err))
			}
		},
	}
	return cmd
}

func findPath(query string) (string, error) {
	baseDir := config.GetBaseDir()
	if baseDir == "" {
		logrus.Fatal("Basedir not set. Run `ph setup` to set it.")
	}
	// Stop scanning once a project is picked or the finder is closed.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mut sync.RWMutex
	paths := []string{}
	go func() {
		for path := range repo.GetRepoPathsChan(ctx, baseDir, true) {
			mut.Lock()
			paths = append(paths, path)
			mut.Unlock()
		}
	}()

	idx, err := fuzzyfinder.Find(
		&paths,
		func(i int) string {
			return paths[i]
		},
		fuzzyfinder.WithQuery(query),
		fuzzyfinder.WithSelectOne(),
		fuzzyfinder.WithHotReloadLock(mut.RLocker()),
	)
	if err != nil {
		return "", err
	}
	mut.RLock()
	defer mut.RUnlock()
	return paths[idx], nil
}
