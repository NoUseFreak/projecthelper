package repo

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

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

func mkdirs(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
}

func receive(t *testing.T, ch <-chan string) (string, bool) {
	t.Helper()
	select {
	case path, ok := <-ch:
		return path, ok
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for the scan")
		return "", false
	}
}

func TestGetRepoPathsPruning(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "owner", "project")
	excluded := filepath.Join(base, "excluded")
	worktree := filepath.Join(base, "worktree")
	inWorktree := filepath.Join(worktree, "nested")
	mkdirs(t,
		filepath.Join(project, ".git"),
		filepath.Join(project, "nested", ".git"),
		filepath.Join(excluded, "project", ".git"),
		filepath.Join(inWorktree, ".git"),
	)
	for _, name := range dependencyDirs {
		mkdirs(t,
			filepath.Join(base, "owner", name, "package", ".git"),
			filepath.Join(worktree, name, "package", ".git"),
		)
	}
	// A worktree has a .git file: it is not listed itself, but is descended into.
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: x\n"), 0644); err != nil {
		t.Fatal(err)
	}
	viper.Set("excludeDirs", []string{excluded})
	t.Cleanup(viper.Reset)

	got, err := GetRepoPaths(base)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if want := []string{project, inWorktree}; !slices.Equal(got, want) {
		t.Errorf("GetRepoPaths() = %v, want %v", got, want)
	}
}

func TestScanLimitsConcurrentReads(t *testing.T) {
	base := t.TempDir()
	want := 0
	for i := range 10 {
		for j := range 10 {
			mkdirs(t, filepath.Join(base, fmt.Sprint(i), fmt.Sprint(j), ".git"))
			want++
		}
	}

	var active, peak atomic.Int32
	s := scanner{
		limit: 4,
		readDir: func(dir string) ([]os.DirEntry, error) {
			n := active.Add(1)
			defer active.Add(-1)
			for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
			}
			time.Sleep(2 * time.Millisecond)
			return os.ReadDir(dir)
		},
	}
	out := make(chan string)
	go func() {
		defer close(out)
		s.scan(context.Background(), base, out)
	}()

	got := 0
	for {
		if _, ok := receive(t, out); !ok {
			break
		}
		got++
	}
	if got != want {
		t.Errorf("found %d repos, want %d", got, want)
	}
	if peak.Load() != 4 {
		t.Errorf("peak concurrent reads = %d, want 4", peak.Load())
	}
}

// A consumer that is not receiving must not stop the directory reads.
func TestScanContinuesWhileConsumerIsBlocked(t *testing.T) {
	base := t.TempDir()
	const repos = 50
	for i := range repos {
		mkdirs(t, filepath.Join(base, fmt.Sprint(i), ".git"))
	}

	var reads atomic.Int32
	s := scanner{limit: 2, readDir: func(dir string) ([]os.DirEntry, error) {
		reads.Add(1)
		return os.ReadDir(dir)
	}}
	out := make(chan string)
	go func() {
		defer close(out)
		s.scan(context.Background(), base, out)
	}()

	deadline := time.Now().Add(10 * time.Second)
	for reads.Load() < repos+1 {
		if time.Now().After(deadline) {
			t.Fatalf("only %d of %d reads done while the consumer was blocked", reads.Load(), repos+1)
		}
		time.Sleep(time.Millisecond)
	}
	for range repos {
		if _, ok := receive(t, out); !ok {
			t.Fatal("scan ended early")
		}
	}
	if path, ok := receive(t, out); ok {
		t.Errorf("unexpected extra path %s", path)
	}
}

func TestCancelStopsScan(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// An endless tree: only cancellation can end this scan.
	endless := t.TempDir()
	mkdirs(t, filepath.Join(endless, "a"), filepath.Join(endless, "b"))
	var active atomic.Int32
	started := make(chan struct{}, 1)
	s := scanner{limit: 4, readDir: func(string) ([]os.DirEntry, error) {
		active.Add(1)
		defer active.Add(-1)
		select {
		case started <- struct{}{}:
		default:
		}
		time.Sleep(time.Millisecond)
		return os.ReadDir(endless)
	}}
	out := make(chan string)
	go func() {
		defer close(out)
		s.scan(ctx, endless, out)
	}()

	<-started
	cancel()
	if path, ok := receive(t, out); ok {
		t.Errorf("unexpected path %s", path)
	}
	deadline := time.Now().Add(10 * time.Second)
	for active.Load() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("reads still running after cancellation")
		}
		time.Sleep(time.Millisecond)
	}
}
