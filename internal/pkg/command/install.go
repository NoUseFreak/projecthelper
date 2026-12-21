package command

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

func getInstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "install",
		Short: fmt.Sprintf("Install the %s command", cmdName),
		Run: func(cmd *cobra.Command, args []string) {
			exec, err := os.Executable()
			if err != nil {
				logrus.Fatal(err)
			}
			installScript(wrapperScript(exec), os.Getenv("SHELL"))
		},
	}
}

func wrapperScript(executable string) string {
	return fmt.Sprintf(`%s () { local script; script=$(PROJECTHELPER_SHELL=1 %s "$@") && eval "$script"; }`, cmdName, shellArg(executable))
}

func installScript(script string, shell string) {
	var shellFile string
	switch filepath.Base(shell) {
	case "bash":
		shellFile = os.Getenv("HOME") + "/.bashrc"
	case "zsh":
		shellFile = os.Getenv("HOME") + "/.zshrc"
	default:
		logrus.Errorf("Shell '%s' not supported", shell)
		logrus.Info("Add the following to your shell config file:")
		logrus.Info(script)
		return
	}

	found, err := upsertScript(shellFile, script)
	if err != nil {
		logrus.Fatal(err)
	}

	if found {
		logrus.Infof("Updated script in %s", shellFile)
	} else {
		logrus.Infof("Added script to %s", shellFile)
	}
}

func upsertScript(shellFile, scriptLine string) (found bool, err error) {
	file, err := os.ReadFile(shellFile)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	lines := strings.Split(string(file), "\n")
	for i, line := range lines {
		// Match only the single-line function emitted by this or older installers.
		if strings.HasPrefix(line, cmdName+" () { eval $(") && strings.HasSuffix(line, " $@) }") ||
			strings.HasPrefix(line, cmdName+" () { local script; script=$(PROJECTHELPER_SHELL=1 ") && strings.HasSuffix(line, ` "$@") && eval "$script"; }`) {
			lines[i] = scriptLine
			found = true
		}
	}
	if !found {
		content := strings.TrimSuffix(string(file), "\n")
		if content != "" {
			content += "\n"
		}
		return false, os.WriteFile(shellFile, []byte(content+scriptLine+"\n"), 0600)
	}

	return found, os.WriteFile(shellFile, []byte(strings.Join(lines, "\n")), 0600)
}
