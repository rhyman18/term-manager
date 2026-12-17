//go:build linux

package terminals

import "golang.org/x/sys/unix"

const ioctlGetTermios = unix.TCGETS
