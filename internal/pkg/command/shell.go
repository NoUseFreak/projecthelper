package command

import "strings"

// shellArg encodes a single literal argument for the Bash and Zsh wrappers.
func shellArg(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
