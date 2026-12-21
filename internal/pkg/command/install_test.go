package command

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWrapperScript(t *testing.T) {
	for _, shell := range []string{"bash", "zsh"} {
		t.Run(shell, func(t *testing.T) {
			interpreter, err := exec.LookPath(shell)
			if err != nil {
				t.Skipf("%s is not installed", shell)
			}
			dir := t.TempDir()
			binary := filepath.Join(dir, "projecthelper's test binary")
			fixture := `#!/bin/sh
[ "$PROJECTHELPER_SHELL" = 1 ] || exit 1
[ "$#" = 2 ] || exit 2
[ "$2" = 'two words' ] || exit 3
case "$1" in
  success) printf '%s\n' 'result=success' ;;
  failure) printf '%s\n' 'result=failure'; exit 7 ;;
  *) exit 4 ;;
esac
`
			if err := os.WriteFile(binary, []byte(fixture), 0700); err != nil {
				t.Fatal(err)
			}
			script := wrapperScript(binary) + "\n" + `
ph success 'two words' || exit 1
[ "$result" = success ] || exit 2
ph failure 'two words'
[ "$?" = 7 ] || exit 3
[ "$result" = success ] || exit 4
`
			if out, err := exec.Command(interpreter, "-c", script).CombinedOutput(); err != nil {
				t.Fatalf("wrapper failed: %v\n%s", err, out)
			}
		})
	}
}

func TestUpsertScriptPreservesUnrelatedLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".zshrc")
	legacy := `ph () { eval $(/old/projecthelper $@) }`
	const unrelated = "# ph notes\nexport PATH=/opt/graphics:$PATH\n"
	if err := os.WriteFile(path, []byte(unrelated+legacy+"\n"), 0640); err != nil {
		t.Fatal(err)
	}
	script := wrapperScript("/new/projecthelper")
	for range 2 {
		if found, err := upsertScript(path, script); err != nil || !found {
			t.Fatalf("upsertScript() = %v, %v; want true, nil", found, err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != unrelated+script+"\n" {
		t.Errorf("unexpected shell config: %q", got)
	}
}
