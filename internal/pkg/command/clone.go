package command

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	giturls "github.com/chainguard-dev/git-urls"
	"github.com/nousefreak/projecthelper/internal/pkg/config"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cloneProtocol string

func getCloneCmd() *cobra.Command {
	cloneCmd := &cobra.Command{
		Use:   "clone REPO_URL",
		Short: "Clone a repository into the project structure",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			dir, err := cloneRepo(args[0])
			if err != nil {
				logrus.Fatal(err)
			}

			fmt.Fprintf(CmdOutput, "cd -- %s\n", shellArg(dir))
		},
	}

	cloneCmd.Flags().StringVarP(&cloneProtocol, "clone-protocol", "p", "ssh", "Clone protocol (ssh, https)")

	return cloneCmd
}

var ErrDirectoryAlreadyExists = fmt.Errorf("Directory already exists")

// Bound the input passed to the Git URL parser. Beyond 2048 bytes its SCP parser
// refuses the URL to avoid a slow regular expression, and Parse would then treat
// it as a local path instead of returning an error.
const maxCloneURLBytes = 2048

func cloneRepo(repo string) (string, error) {
	if len(repo) > maxCloneURLBytes {
		return "", fmt.Errorf("repository URL exceeds %d bytes", maxCloneURLBytes)
	}
	baseDir := config.GetBaseDir()
	repoURL, err := giturls.Parse(repo)
	if err != nil {
		return "", fmt.Errorf("Error cleaning repo URL: %w", err)
	}
	repoPath, err := makePath(repoURL)
	if err != nil {
		return "", fmt.Errorf("Error parsing repo URL: %s", err)
	}
	gitURL, err := makeURL(repoURL, viper.GetStringMapString("renameRepo"))
	if err != nil {
		return "", fmt.Errorf("Error making git URL: %s", err)
	}
	targetDir := strings.ToLower(filepath.Join(baseDir, repoPath))

	if stat, err := os.Stat(targetDir); err == nil && stat.IsDir() {
		// check if directory is empty
		if _, err := os.ReadDir(targetDir); err == nil {
			return "", fmt.Errorf("Directory %s already exists and is not empty: %w", targetDir, ErrDirectoryAlreadyExists)
		}
	}

	fmt.Fprintf(CmdOutput, "(printf '\\033[0;32m*\\033[0m Cloning into %%s\\n' %s && git clone -q -- %s %s);\n", shellArg(targetDir), shellArg(gitURL), shellArg(targetDir))

	return targetDir, nil
}

func makeURL(u *url.URL, renameRepo map[string]string) (string, error) {
	if u.Scheme == "http" || u.Scheme == "https" {
		return u.String(), nil
	}

	for host, match := range renameRepo {
		r := regexp.MustCompile(regexp.QuoteMeta(match))
		if r.MatchString(u.String()) {
			u.Host = host
		}
	}

	return u.String(), nil
}

func makePath(u *url.URL) (string, error) {
	return fmt.Sprintf("%s/%s", u.Hostname(), strings.TrimSuffix(u.Path, ".git")), nil
}
