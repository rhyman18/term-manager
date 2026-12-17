//go:build darwin || linux

package terminals

import (
	"log/slog"
	"os"
	"regexp"
	"time"

	"golang.org/x/sys/unix"
)

const echoSettle = 150 * time.Millisecond

var promptText = regexp.MustCompile(`\[sudo[:\]]|(?i)(password|passphrase|kata sandi|pin)[^\n]{0,80}:\s*$`)

// NOTE: ECHO off alone is not a password prompt (vim and less turn it off
// too). sudo.ws, ssh and stty -echo keep ICANON on; sudo-rs turns ICANON off
// but ECHONL on; anything else counts only when the prompt text matches.
func passwordPrompt(lflag uint64, line []byte) bool {
	switch {
	case lflag&unix.ECHO != 0:
		return false
	case lflag&unix.ICANON != 0, lflag&unix.ECHONL != 0:
		return true
	default:
		return promptText.Match(line)
	}
}

func localFlags(ptmx *os.File) (uint64, error) {
	var lflag uint64
	err := ioctl(ptmx, func(fd int) error {
		t, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
		if err != nil {
			return err
		}
		lflag = uint64(t.Lflag)
		return nil
	})

	return lflag, err
}

// NOTE: many programs print the prompt before they turn echo off, so the
// check runs on every chunk and once more after output settles.
func (s *Session) watchEcho() {
	s.checkEcho()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.echoTimer == nil {
		s.echoTimer = time.AfterFunc(echoSettle, s.checkEcho)
		return
	}
	s.echoTimer.Reset(echoSettle)
}

func (s *Session) checkEcho() {
	defer recoverPanic("echo", s.ID)

	lflag, err := localFlags(s.ptmx)
	if err != nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	password := passwordPrompt(lflag, s.scan.lastLine())
	if password == s.password || s.exited {
		return
	}
	s.password = password
	s.broadcast(control(map[string]any{"t": "echo", "on": !password}))
	slog.Info("terminals: password prompt", "session", s.ID, "waiting", password)
}
