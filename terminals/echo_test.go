//go:build darwin || linux

package terminals

import (
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestPasswordPrompt(t *testing.T) {
	tests := []struct {
		name  string
		lflag uint64
		line  string
		want  bool
	}{
		{"echo on", unix.ECHO | unix.ICANON, "[sudo] password for me: ", false},
		{"sudo.ws, stty -echo", unix.ICANON, "", true},
		{"sudo-rs", unix.ECHONL, "", true},
		{"raw with sudo prompt", 0, "[sudo: authenticate] Password: ", true},
		{"raw with ssh prompt", 0, "me@host's password: ", true},
		{"raw with indonesian prompt", 0, "Kata sandi: ", true},
		{"vim", 0, "-- INSERT --", false},
		{"less", 0, ":", false},
		{"text mentions password", 0, "password changed for me", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := passwordPrompt(tt.lflag, []byte(tt.line)); got != tt.want {
				t.Fatalf("passwordPrompt = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEchoOffIsReportedAndInputIsNotEchoed(t *testing.T) {
	m, _ := testManager(t, shellPath(t, "zsh"))
	s := spawn(t, m, Spec{Command: `stty -echo; read -r x; stty echo; echo "read-$x"`})
	c, _, _ := s.attach()
	defer s.detach(c)

	waitEcho(t, c, false)
	if !s.attachState().Password {
		t.Fatal("state does not report the password prompt")
	}
	if err := s.Write(t.Context(), []byte("hunter2\r")); err != nil {
		t.Fatal(err)
	}
	waitEcho(t, c, true)

	out := expectOutput(t, s, "read-hunter2")
	if n := strings.Count(out, "hunter2"); n != 1 {
		t.Fatalf("the secret appears %d times in %q", n, out)
	}
}

func TestRawModeWithoutAPromptIsNotAPassword(t *testing.T) {
	m, _ := testManager(t, shellPath(t, "zsh"))
	s := spawn(t, m, Spec{Command: `stty -echo -icanon; printf 'raw-%s' mode; sleep 1; stty sane`})
	c, _, _ := s.attach()
	defer s.detach(c)
	expectOutput(t, s, "raw-mode")

	timeout := time.After(700 * time.Millisecond)
	for {
		select {
		case f := <-c.frames:
			if f.text && strings.Contains(string(f.data), `"echo"`) {
				t.Fatalf("raw mode reported as password: %s", f.data)
			}
		case <-timeout:
			return
		}
	}
}

func waitEcho(t *testing.T, c *client, on bool) {
	t.Helper()
	want := `"on":false`
	if on {
		want = `"on":true`
	}
	timeout := time.After(5 * time.Second)
	for {
		select {
		case f := <-c.frames:
			if f.text && strings.Contains(string(f.data), `"echo"`) {
				if !strings.Contains(string(f.data), want) {
					t.Fatalf("echo message %s, want %s", f.data, want)
				}
				return
			}
		case <-timeout:
			t.Fatalf("no echo message with %s", want)
		}
	}
}

func (s *Session) attachState() state {
	c, _, st := s.attach()
	s.detach(c)

	return st
}
