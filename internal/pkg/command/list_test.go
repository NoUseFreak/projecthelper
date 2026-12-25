//go:build unix

package command

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestReaderGone(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	if readerGone(w) {
		t.Error("readerGone() = true while the pipe is open")
	}
	r.Close()
	if !readerGone(w) {
		t.Error("readerGone() = false after the reader closed")
	}

	file, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if readerGone(file) {
		t.Error("readerGone() = true for a regular file")
	}
}

func TestListRepos(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "owner", "project")
	if err := os.MkdirAll(filepath.Join(project, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	listRepos(context.Background(), base, w)
	w.Close()
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if want := project + "\n"; string(got) != want {
		t.Errorf("listRepos() wrote %q, want %q", got, want)
	}
}
