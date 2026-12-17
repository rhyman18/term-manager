//go:build darwin || linux

package terminals

import (
	"os"

	"golang.org/x/sys/unix"
)

const (
	minCols = 2
	maxCols = 500
	minRows = 2
	maxRows = 200
)

// NOTE: ptmx.Fd() switches the master back to blocking mode, so every ioctl
// goes through SyscallConn instead.
func ioctl(ptmx *os.File, fn func(fd int) error) error {
	conn, err := ptmx.SyscallConn()
	if err != nil {
		return err
	}

	var inner error
	if err := conn.Control(func(fd uintptr) { inner = fn(int(fd)) }); err != nil {
		return err
	}

	return inner
}

func setSize(ptmx *os.File, cols, rows int) error {
	return ioctl(ptmx, func(fd int) error {
		return unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, &unix.Winsize{Col: uint16(cols), Row: uint16(rows)})
	})
}

func foregroundGroup(ptmx *os.File) (int, error) {
	var pgrp int
	err := ioctl(ptmx, func(fd int) error {
		var err error
		pgrp, err = unix.IoctlGetInt(fd, unix.TIOCGPGRP)
		return err
	})

	return pgrp, err
}

func clampSize(cols, rows int) (int, int) {
	return min(max(cols, minCols), maxCols), min(max(rows, minRows), maxRows)
}
