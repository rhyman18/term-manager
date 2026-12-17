//go:build darwin || linux

package terminals

import (
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

const (
	DefaultCols = 120
	DefaultRows = 30
)

var (
	ErrNotFound = errors.New("terminals: session not found")
	ErrNoDir    = errors.New("terminals: working directory does not exist")
	errExited   = errors.New("terminals: session has exited")
	errClosed   = errors.New("terminals: manager is shutting down")
	errRunning  = errors.New("terminals: session is still running")
)

type Spec struct {
	ID      string
	Command string
	Dir     string
	Env     map[string]string
	Cols    int
	Rows    int
}

type Manager struct {
	env []string
	dir string

	setup      sync.Once
	shell      string
	integrated bool

	mu       sync.Mutex
	sessions map[string]*Session
	closed   bool
}

func NewManager(base []string, dir string) *Manager {
	return &Manager{env: cleanEnv(base), dir: dir, sessions: map[string]*Session{}}
}

func (m *Manager) Spawn(spec Spec) (*Session, error) {
	m.setup.Do(func() {
		m.shell = resolveShell(m.env)
		if err := writeIntegration(m.dir); err != nil {
			slog.Error("terminals: cannot write shell integration, sessions run without it", "dir", m.dir, "error", err)
			return
		}
		m.integrated = true
	})

	dir, err := m.workDir(spec.Dir)
	if err != nil {
		return nil, err
	}

	sh := shellCommand{path: m.shell, args: []string{"-" + filepath.Base(m.shell)}}
	if m.integrated {
		sh = shellFor(m.shell, m.dir, m.env)
	}
	env := withEnv(withEnv(slices.Clone(m.env), sh.env), spec.Env)
	cols, rows := clampSize(orDefault(spec.Cols, DefaultCols), orDefault(spec.Rows, DefaultRows))

	if err := m.reserve(spec.ID); err != nil {
		return nil, err
	}
	s, err := start(spec.ID, sh, dir, env, cols, rows)
	if err != nil {
		slog.Error("terminals: cannot start the shell", "session", spec.ID, "shell", m.shell, "error", err)
		return nil, err
	}

	m.mu.Lock()
	closed := m.closed
	if !closed {
		m.sessions[spec.ID] = s
	}
	m.mu.Unlock()
	if closed {
		s.kill()
		return nil, errClosed
	}

	slog.Info("terminals: session started", "session", s.ID, "pid", s.pid, "shell", filepath.Base(m.shell), "cols", cols, "rows", rows)
	if spec.Command != "" {
		go s.typeWhenReady(spec.Command, sh.marks)
	}

	return s, nil
}

func (m *Manager) Get(id string) (*Session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]

	return s, ok
}

func (m *Manager) Live() map[string]bool {
	m.mu.Lock()
	sessions := slices.Collect(maps.Values(m.sessions))
	m.mu.Unlock()

	live := make(map[string]bool, len(sessions))
	for _, s := range sessions {
		live[s.ID] = s.Alive()
	}

	return live
}

func (m *Manager) Kill(id string) error {
	m.mu.Lock()
	s, ok := m.sessions[id]
	delete(m.sessions, id)
	m.mu.Unlock()
	if !ok {
		return ErrNotFound
	}

	s.kill()
	slog.Info("terminals: session closed", "session", id, "pid", s.pid)

	return nil
}

func (m *Manager) KillMany(ids []string) {
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Go(func() { _ = m.Kill(id) })
	}
	wg.Wait()
}

func (m *Manager) Shutdown() {
	m.mu.Lock()
	m.closed = true
	sessions := slices.Collect(maps.Values(m.sessions))
	m.sessions = map[string]*Session{}
	m.mu.Unlock()

	var wg sync.WaitGroup
	for _, s := range sessions {
		wg.Go(s.kill)
	}
	wg.Wait()
	if len(sessions) > 0 {
		slog.Info("terminals: all sessions stopped", "count", len(sessions))
	}
}

func (m *Manager) reserve(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errClosed
	}
	if s, ok := m.sessions[id]; ok && s.Alive() {
		return errRunning
	}

	return nil
}

func (m *Manager) workDir(dir string) (string, error) {
	if dir == "" {
		dir = envValue(m.env, "HOME")
	}
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = home
	}

	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("%w: %s", ErrNoDir, dir)
	}

	return dir, nil
}

func orDefault(v, fallback int) int {
	if v <= 0 {
		return fallback
	}

	return v
}
