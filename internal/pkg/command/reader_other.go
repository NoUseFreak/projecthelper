//go:build !unix

package command

import "os"

// readerGone is not supported here; the next failing write ends the command.
func readerGone(*os.File) bool {
	return false
}
