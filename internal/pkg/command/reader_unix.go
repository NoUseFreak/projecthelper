//go:build unix

package command

import (
	"os"

	"golang.org/x/sys/unix"
)

// readerGone reports whether the other end of f, such as a pipe, was closed.
func readerGone(f *os.File) bool {
	// macOS only reports a hangup when some event is requested.
	fds := []unix.PollFd{{Fd: int32(f.Fd()), Events: unix.POLLOUT}}
	n, err := unix.Poll(fds, 0)
	// POLLNVAL is ignored: macOS sets it for devices it cannot poll.
	return err == nil && n > 0 && fds[0].Revents&(unix.POLLHUP|unix.POLLERR) != 0
}
