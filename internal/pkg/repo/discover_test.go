package repo

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/spf13/viper"
)

func TestGetRepoPathsSkippingDirectoryName(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "src")
	regular := filepath.Join(base, "owner", "project")
	similar := filepath.Join(base, "owner", ".worktrees-backup", "project")
	underWorktrees := filepath.Join(base, "owner", ".worktrees", "session", "project")
	for _, path := range []string{regular, similar, underWorktrees} {
		if err := os.MkdirAll(filepath.Join(path, ".git"), 0755); err != nil {
			t.Fatal(err)
		}
	}

	extra := filepath.Join(root, "extra", "project")
	extraWorktree := filepath.Join(root, "extra", ".worktrees", "session")
	viper.Set("extraDirs", []string{extra, extraWorktree})
	t.Cleanup(viper.Reset)

	for _, tc := range []struct {
		name         string
		base         string
		skipDirNames []string
		want         []string
	}{
		{"skip .worktrees", base, []string{".worktrees"}, []string{regular, similar, extra}},
		{"base inside .worktrees", underWorktrees, []string{".worktrees"}, []string{extra}},
		{"no exclusions", base, nil, []string{regular, similar, underWorktrees, extra, extraWorktree}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := GetRepoPaths(tc.base, tc.skipDirNames...)
			if err != nil {
				t.Fatal(err)
			}
			for i, path := range got {
				got[i] = filepath.Clean(path)
			}
			slices.Sort(got)
			slices.Sort(tc.want)
			if !slices.Equal(got, tc.want) {
				t.Errorf("GetRepoPaths() = %v, want %v", got, tc.want)
			}
		})
	}
}
