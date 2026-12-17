//go:build darwin

package terminals

import "os"

// shortcut: the darwin PTY master cannot be polled, so a read blocked on output from a grandchild that keeps the tty open leaks one goroutine and fd until it exits; acceptable for a single-user tool, revisit if sessions churn heavily.
func makeNonblocking(*os.File) error {
	return nil
}
