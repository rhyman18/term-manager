//go:build darwin

package terminals

import "golang.org/x/sys/unix"

const ioctlGetTermios = unix.TIOCGETA
