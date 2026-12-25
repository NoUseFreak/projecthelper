package repo

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/viper"
)

func ExpandPath(path string) string {
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return home + path[1:]
	}
	return os.ExpandEnv(path)
}

func extraDirs() []string {
	paths := viper.GetStringSlice("extraDirs")
	for i, path := range paths {
		paths[i] = ExpandPath(path)
	}

	return paths
}

// maxConcurrentReads bounds the directory reads one scan has in flight. A
// goroutine blocked in a read holds an OS thread, so this also bounds threads.
const maxConcurrentReads = 6

// dependencyDirs are never descended into: they hold downloaded dependencies, often
// in a huge number of directories. A basedir or extraDirs entry inside one still works.
var dependencyDirs = []string{
	"node_modules", "bower_components", // JavaScript
	"vendor",        // Go, PHP, Ruby
	".venv", "venv", // Python
	".terraform", ".terragrunt-cache",
	"Pods", "Carthage", // Apple platforms
}

// GetRepoPathsChan streams the repositories below basedir. The channel is closed
// when the scan completes or ctx is cancelled. Callers that stop receiving early
// must cancel ctx to stop the scan.
func GetRepoPathsChan(ctx context.Context, basedir string, includeExtras bool, skipDirNames ...string) <-chan string {
	basedir = ExpandPath(basedir)
	out := make(chan string)
	go func() {
		defer close(out)
		if includeExtras {
			for _, p := range extraDirs() {
				if hasSkippedDir(p, skipDirNames) {
					continue
				}
				select {
				case out <- p:
				case <-ctx.Done():
					return
				}
			}
		}

		if hasSkippedDir(basedir, skipDirNames) {
			return
		}

		s := scanner{
			limit:        maxConcurrentReads,
			readDir:      os.ReadDir,
			excludeDirs:  excludeDirs(),
			skipDirNames: skipDirNames,
		}
		s.scan(ctx, basedir, out)
	}()

	return out
}

type scanner struct {
	limit        int
	readDir      func(string) ([]os.DirEntry, error)
	excludeDirs  []string
	skipDirNames []string
}

type dirResult struct {
	path    string
	isRepo  bool
	subdirs []string
}

// scan walks root breadth-first. Workers only read directories; this goroutine
// owns the queue and sends to out, so a slow consumer never blocks a worker.
func (s scanner) scan(ctx context.Context, root string, out chan<- string) {
	jobs := make(chan string)
	defer close(jobs)
	// Buffered for every worker, so none is left blocked after cancellation.
	results := make(chan dirResult, s.limit)
	for range s.limit {
		go func() {
			for dir := range jobs {
				results <- s.inspect(dir)
			}
		}()
	}

	queue := []string{root}
	var found []string
	active := 0
	for len(queue)+len(found)+active > 0 {
		if ctx.Err() != nil {
			return
		}

		// A nil channel disables its select case when there is nothing to send.
		var jobsCh, outCh chan<- string
		var nextDir, nextRepo string
		if len(queue) > 0 {
			jobsCh, nextDir = jobs, queue[0]
		}
		if len(found) > 0 {
			outCh, nextRepo = out, found[0]
		}

		select {
		case jobsCh <- nextDir:
			queue = queue[1:]
			active++
		case r := <-results:
			active--
			if r.isRepo {
				found = append(found, r.path)
			}
			queue = append(queue, r.subdirs...)
		case outCh <- nextRepo:
			found = found[1:]
		case <-ctx.Done():
			return
		}
	}
}

func (s scanner) inspect(dir string) dirResult {
	entries, err := s.readDir(dir)
	if err != nil {
		return dirResult{path: dir}
	}
	var subdirs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if entry.Name() == ".git" {
			return dirResult{path: dir, isRepo: true}
		}
		child := dir + "/" + entry.Name()
		if slices.Contains(dependencyDirs, entry.Name()) || slices.Contains(s.skipDirNames, entry.Name()) || slices.Contains(s.excludeDirs, child) {
			continue
		}
		subdirs = append(subdirs, child)
	}
	return dirResult{path: dir, subdirs: subdirs}
}

func hasSkippedDir(path string, skipDirNames []string) bool {
	if len(skipDirNames) == 0 {
		return false
	}
	for _, part := range strings.Split(filepath.ToSlash(filepath.Clean(path)), "/") {
		if slices.Contains(skipDirNames, part) {
			return true
		}
	}
	return false
}

func excludeDirs() []string {
	excludes := []string{}
	for _, exclude := range viper.GetStringSlice("excludeDirs") {
		excludes = append(excludes, ExpandPath(exclude))
	}
	return excludes
}

func GetRepoPathsAsync(baseDir string, result *[]string, skipDirNames ...string) error {
	ch := GetRepoPathsChan(context.Background(), baseDir, true, skipDirNames...)
	for p := range ch {
		*result = append(*result, p)
	}
	return nil
}

func GetRepoPaths(baseDir string, skipDirNames ...string) ([]string, error) {
	result := []string{}
	err := GetRepoPathsAsync(baseDir, &result, skipDirNames...)

	return result, err
}

func FilterRepoPaths(paths []string, filter string) []string {
	result := []string{}
	for _, path := range paths {
		if strings.Contains(path, filter) {
			result = append(result, path)
		}
	}
	return result
}
