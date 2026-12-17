//go:build linux

package terminals

import (
	"os"

	"golang.org/x/sys/unix"
)

// NOTE: pty.Open leaves the Linux master blocking; O_NONBLOCK lets Close interrupt a pending Read.
func makeNonblocking(ptmx *os.File) error {
	return ioctl(ptmx, func(fd int) error { return unix.SetNonblock(fd, true) })
}
