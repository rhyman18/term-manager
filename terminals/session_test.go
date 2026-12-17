//go:build darwin || linux

package terminals

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func shellPath(t *testing.T, name string) string {
	t.Helper()
	path, err := exec.LookPath(name)
	if err != nil {
		t.Skipf("%s is not installed", name)
	}

	return path
}

func testManager(t *testing.T, shell string, extra ...string) (*Manager, string) {
	t.Helper()
	home := t.TempDir()
	base := append([]string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "SHELL=" + shell, "USER=" + os.Getenv("USER")}, extra...)
	m := NewManager(base, filepath.Join(t.TempDir(), "shell"))
	t.Cleanup(m.Shutdown)

	return m, home
}

func spawn(t *testing.T, m *Manager, spec Spec) *Session {
	t.Helper()
	if spec.ID == "" {
		spec.ID = t.Name()
	}
	s, err := m.Spawn(spec)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func expectOutput(t *testing.T, s *Session, want string) string {
	t.Helper()
	c, snapshot, _ := s.attach()
	defer s.detach(c)

	out := bytes.NewBuffer(snapshot)
	timeout := time.After(8 * time.Second)
	for !bytes.Contains(out.Bytes(), []byte(want)) {
		select {
		case f := <-c.frames:
			if !f.text {
				out.Write(f.data)
			}
		case <-timeout:
			t.Fatalf("output lacks %q:\n%q", want, out.String())
		}
	}

	return out.String()
}

func TestShellsRunTheShortcutCommand(t *testing.T) {
	tests := []struct{ shell, command string }{
		{"zsh", "echo tm-$((6*7))-$TM_SPEC"},
		{"bash", "echo tm-$((6*7))-$TM_SPEC"},
		{"fish", "echo tm-(math 6 \\* 7)-$TM_SPEC"},
	}
	for _, tt := range tests {
		t.Run(tt.shell, func(t *testing.T) {
			t.Parallel()
			m, _ := testManager(t, shellPath(t, tt.shell))
			s := spawn(t, m, Spec{Command: tt.command, Env: map[string]string{"TM_SPEC": "spec"}})

			expectOutput(t, s, "tm-42-spec")
		})
	}
}

func TestShellIntegrationMarksCommands(t *testing.T) {
	for _, name := range []string{"zsh", "bash", "fish"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			shell := shellPath(t, name)
			m, _ := testManager(t, shell)
			s := spawn(t, m, Spec{Command: "false"})

			out := expectOutput(t, s, "\x1b]133;D;1\a")
			if !strings.Contains(out, "\x1b]133;A") {
				t.Fatalf("no prompt mark in %q", out)
			}
			if hasPS0(t, name, shell) && !strings.Contains(out, "\x1b]133;C") {
				t.Fatalf("no command start mark in %q", out)
			}
		})
	}
}

func TestFailedCommandStaysUntilAcknowledged(t *testing.T) {
	m, _ := testManager(t, shellPath(t, "zsh"))
	s := spawn(t, m, Spec{Command: "false"})
	expectOutput(t, s, "\x1b]133;D;1\a")
	failed := func() int {
		c, _, st := s.attach()
		s.detach(c)
		return st.Failed
	}

	if got := failed(); got != 1 {
		t.Fatalf("failed = %d after `false`, want 1", got)
	}
	s.Ack()
	if got := failed(); got != 0 {
		t.Fatalf("failed = %d after ack, want 0", got)
	}
	if err := s.Write(t.Context(), []byte("(exit 3)\r")); err != nil {
		t.Fatal(err)
	}
	expectOutput(t, s, "\x1b]133;D;3\a")
	if got := failed(); got != 3 {
		t.Fatalf("failed = %d after `(exit 3)`, want 3", got)
	}
	if err := s.Write(t.Context(), []byte("true\r")); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); failed() != 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("failed = %d after a later success, want 0", failed())
		}
	}
}

func hasPS0(t *testing.T, name, shell string) bool {
	if name != "bash" {
		return true
	}
	out, err := exec.Command(shell, "-c", `echo "${BASH_VERSINFO[0]} ${BASH_VERSINFO[1]}"`).Output()
	if err != nil {
		t.Fatal(err)
	}
	var major, minor int
	fields := strings.Fields(string(out))
	major, _ = strconv.Atoi(fields[0])
	minor, _ = strconv.Atoi(fields[1])

	return major > 4 || major == 4 && minor >= 4
}

func TestZshStillLoadsTheUserConfig(t *testing.T) {
	shell := shellPath(t, "zsh")
	t.Run("home", func(t *testing.T) {
		m, home := testManager(t, shell)
		writeStartupFiles(t, home, ".zshenv", ".zprofile", ".zshrc", ".zlogin")
		s := spawn(t, m, Spec{Command: `echo "got:$TM_ZSHENV$TM_ZPROFILE$TM_ZSHRC$TM_ZLOGIN:${ZDOTDIR:-unset}"`})

		expectOutput(t, s, "got:.zshenv.zprofile.zshrc.zlogin:unset")
	})
	t.Run("zdotdir", func(t *testing.T) {
		dir := t.TempDir()
		m, _ := testManager(t, shell, "ZDOTDIR="+dir)
		writeStartupFiles(t, dir, ".zshrc")
		s := spawn(t, m, Spec{Command: `echo "got:$TM_ZSHRC:$ZDOTDIR"`})

		expectOutput(t, s, "got:.zshrc:"+dir)
	})
}

func TestBashStillLoadsTheUserProfile(t *testing.T) {
	m, home := testManager(t, shellPath(t, "bash"))
	writeStartupFiles(t, home, ".bash_profile")
	s := spawn(t, m, Spec{Command: `echo "got:$TM_BASH_PROFILE"`})

	expectOutput(t, s, "got:.bash_profile")
}

func writeStartupFiles(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		variable := "TM_" + strings.ToUpper(strings.TrimPrefix(name, "."))
		if err := os.WriteFile(filepath.Join(dir, name), []byte("export "+variable+"="+name+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestKillStopsTheWholeSession(t *testing.T) {
	tests := map[string]string{
		"hangup":  "sleep 1000",
		"ignored": "trap '' HUP; sleep 1000",
	}
	for name, command := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m, _ := testManager(t, shellPath(t, "zsh"))
			s := spawn(t, m, Spec{Command: command})
			expectOutput(t, s, "\x1b]133;C")
			pgrp := waitForeground(t, s)

			began := time.Now()
			if err := m.Kill(s.ID); err != nil {
				t.Fatal(err)
			}
			if took := time.Since(began); took > 4*time.Second {
				t.Fatalf("kill took %s", took)
			}
			for _, target := range []int{s.pid, -pgrp} {
				if err := unix.Kill(target, 0); !errors.Is(err, unix.ESRCH) {
					t.Errorf("process %d still exists: %v", target, err)
				}
			}
			if _, ok := m.Get(s.ID); ok {
				t.Error("killed session still listed")
			}
		})
	}
}

func waitForeground(t *testing.T, s *Session) int {
	t.Helper()
	for range 100 {
		if pgrp, err := foregroundGroup(s.ptmx); err == nil && pgrp > 1 && pgrp != s.pid {
			return pgrp
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the command never became the foreground job")

	return 0
}

func TestResizeReachesTheShell(t *testing.T) {
	m, _ := testManager(t, shellPath(t, "zsh"))
	s := spawn(t, m, Spec{})
	expectOutput(t, s, "\x1b]133;A")

	c, _, _ := s.attach()
	defer s.detach(c)
	if err := s.Resize(100, 40); err != nil {
		t.Fatal(err)
	}
	if f := <-c.frames; string(f.data) != `{"cols":100,"rows":40,"t":"size"}` {
		t.Fatalf("frame = %s", f.data)
	}
	if err := s.Write(t.Context(), []byte("stty size\r")); err != nil {
		t.Fatal(err)
	}

	expectOutput(t, s, "40 100")
}

func TestTheServerAnswersDeviceAttributes(t *testing.T) {
	m, _ := testManager(t, shellPath(t, "zsh"))
	s := spawn(t, m, Spec{Command: `printf '\e[c'; read -rs -t 2 -d c reply; echo "da:${reply#?}"`})

	expectOutput(t, s, "da:[?1;2")
}

func TestReplayRestoresTheAlternateScreen(t *testing.T) {
	m, _ := testManager(t, shellPath(t, "zsh"))
	s := spawn(t, m, Spec{Command: `printf '\e[?1049hALT-%s' ON`})
	expectOutput(t, s, "ALT-ON")

	c, snapshot, st := s.attach()
	defer s.detach(c)
	if !st.Alive || st.Cols != DefaultCols || st.Rows != DefaultRows {
		t.Fatalf("state = %+v", st)
	}
	if bytes.LastIndex(snapshot, []byte("\x1b[?1049h")) < bytes.Index(snapshot, []byte("ALT-ON")) {
		t.Fatalf("snapshot = %q", snapshot)
	}
}

func TestExitReportsTheCode(t *testing.T) {
	m, _ := testManager(t, shellPath(t, "zsh"))
	s := spawn(t, m, Spec{})
	expectOutput(t, s, "\x1b]133;A")
	c, _, _ := s.attach()
	defer s.detach(c)

	if err := s.Write(t.Context(), []byte("exit 3\r")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-s.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("session did not exit")
	}

	for f := range c.frames {
		if !f.text {
			continue
		}
		var msg struct {
			T    string `json:"t"`
			Code int    `json:"code"`
		}
		if err := json.Unmarshal(f.data, &msg); err != nil {
			t.Fatal(err)
		}
		if msg.T != "exit" || msg.Code != 3 {
			t.Fatalf("message = %+v", msg)
		}
		break
	}
	if m.Live()[s.ID] {
		t.Fatal("exited session reported alive")
	}
}

func TestSpawnRejectsAMissingDirectory(t *testing.T) {
	m, home := testManager(t, shellPath(t, "zsh"))

	if _, err := m.Spawn(Spec{ID: "x", Dir: filepath.Join(home, "missing")}); err == nil {
		t.Fatal("spawned in a missing directory")
	}
}

func TestKillManyStopsSessionsInParallel(t *testing.T) {
	m, _ := testManager(t, shellPath(t, "zsh"))
	var ids []string
	for i := range 3 {
		s := spawn(t, m, Spec{ID: "stubborn-" + strconv.Itoa(i), Command: "trap '' HUP; sleep 1000"})
		expectOutput(t, s, "\x1b]133;C")
		ids = append(ids, s.ID)
	}

	began := time.Now()
	m.KillMany(ids)
	if took := time.Since(began); took > 4*time.Second {
		t.Fatalf("killing 3 stubborn sessions took %s", took)
	}
	if len(m.Live()) != 0 {
		t.Fatalf("sessions left: %v", m.Live())
	}
}
