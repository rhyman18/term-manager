//go:build darwin || linux

package terminals

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"runtime/debug"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

const (
	clientBuffer = 256
	killGrace    = 3 * time.Second
	drainTimeout = 2 * time.Second
)

var da1Reply = []byte("\x1b[?1;2c")

type frame struct {
	text bool
	data []byte
}

type client struct {
	frames chan frame
	gone   chan struct{}
	once   sync.Once
}

func (c *client) send(f frame) bool {
	select {
	case c.frames <- f:
		return true
	default:
		c.drop()
		return false
	}
}

func (c *client) drop() {
	c.once.Do(func() { close(c.gone) })
}

type state struct {
	Cols     int
	Rows     int
	Alive    bool
	Code     int
	Password bool
	Failed   int
}

type Session struct {
	ID   string
	pid  int
	cmd  *exec.Cmd
	ptmx *os.File

	input      chan []byte
	done       chan struct{}
	prompt     chan struct{}
	promptOnce sync.Once

	mu         sync.Mutex
	ring       *ring
	scan       *scanner
	clients    map[*client]struct{}
	cols       int
	rows       int
	lastOutput time.Time
	exited     bool
	exitCode   int
	password   bool
	echoTimer  *time.Timer
	ran        bool
	failed     int
}

func start(id string, sh shellCommand, dir string, env []string, cols, rows int) (*Session, error) {
	cmd := &exec.Cmd{Path: sh.path, Args: sh.args, Dir: dir, Env: env}
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		return nil, err
	}
	if err := makeNonblocking(ptmx); err != nil {
		slog.Warn("terminals: cannot make the PTY non-blocking", "session", id, "error", err)
	}

	s := &Session{
		ID:      id,
		pid:     cmd.Process.Pid,
		cmd:     cmd,
		ptmx:    ptmx,
		input:   make(chan []byte, 64),
		done:    make(chan struct{}),
		prompt:  make(chan struct{}),
		ring:    newRing(),
		scan:    newScanner(),
		clients: map[*client]struct{}{},
		cols:    cols,
		rows:    rows,
	}

	readDone := make(chan struct{})
	go s.readLoop(readDone)
	go s.writeLoop()
	go s.wait(readDone)

	return s, nil
}

func (s *Session) Done() <-chan struct{} {
	return s.done
}

func (s *Session) Alive() bool {
	select {
	case <-s.done:
		return false
	default:
		return true
	}
}

func (s *Session) Write(ctx context.Context, p []byte) error {
	select {
	case s.input <- p:
		return nil
	case <-s.done:
		return errExited
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Session) Resize(cols, rows int) error {
	cols, rows = clampSize(cols, rows)

	s.mu.Lock()
	defer s.mu.Unlock()
	if cols == s.cols && rows == s.rows {
		return nil
	}
	if err := setSize(s.ptmx, cols, rows); err != nil {
		return err
	}
	s.cols, s.rows = cols, rows
	s.broadcast(control(map[string]any{"t": "size", "cols": cols, "rows": rows}))

	return nil
}

func (s *Session) attach() (*client, []byte, state) {
	c := &client{frames: make(chan frame, clientBuffer), gone: make(chan struct{})}

	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot := append(s.ring.snapshot(), s.scan.replay()...)
	st := state{Cols: s.cols, Rows: s.rows, Alive: !s.exited, Code: s.exitCode, Password: s.password, Failed: s.failed}
	s.clients[c] = struct{}{}
	if s.scan.altScreen() && !s.exited {
		go s.redraw()
	}

	return c, snapshot, st
}

// Ack records that the user has seen the last failed command, so a fresh
// client does not flag it again.
func (s *Session) Ack() {
	s.mu.Lock()
	s.failed = 0
	s.mu.Unlock()
}

func (s *Session) detach(c *client) {
	s.mu.Lock()
	delete(s.clients, c)
	s.mu.Unlock()
	c.drop()
}

func (s *Session) kill() {
	if !s.Alive() {
		return
	}

	pgrp, err := foregroundGroup(s.ptmx)
	if err != nil {
		pgrp = 0
	}
	targets := hangupTargets(pgrp, s.pid)
	for _, target := range targets {
		_ = unix.Kill(target, unix.SIGHUP)
	}

	select {
	case <-s.done:
	case <-time.After(killGrace):
		slog.Warn("terminals: session ignored SIGHUP, killing", "session", s.ID, "pid", s.pid)
		// NOTE: the foreground job may have changed during the grace period
		// (a command that had just started), so look it up again.
		if now, err := foregroundGroup(s.ptmx); err == nil {
			targets = append(targets, hangupTargets(now, s.pid)...)
		}
		for _, target := range targets {
			_ = unix.Kill(target, unix.SIGKILL)
		}
		<-s.done
	}
}

func hangupTargets(pgrp, pid int) []int {
	if pgrp > 1 && pgrp != pid {
		return []int{-pgrp, -pid}
	}

	return []int{-pid}
}

// NOTE: vim and other full-screen programs only repaint on SIGWINCH, so a
// fresh client nudges the height to make them redraw what the ring lost.
func (s *Session) redraw() {
	defer recoverPanic("redraw", s.ID)

	s.mu.Lock()
	_ = setSize(s.ptmx, s.cols, max(s.rows-1, minRows))
	s.mu.Unlock()
	time.Sleep(50 * time.Millisecond)
	s.mu.Lock()
	_ = setSize(s.ptmx, s.cols, s.rows)
	s.mu.Unlock()
}

func (s *Session) readLoop(done chan<- struct{}) {
	defer close(done)
	defer recoverPanic("read", s.ID)

	buf := make([]byte, 64<<10)
	for {
		n, err := s.ptmx.Read(buf)
		if n > 0 {
			s.output(bytes.Clone(buf[:n]))
		}
		if err != nil {
			if !endOfOutput(err) {
				slog.Warn("terminals: PTY read failed", "session", s.ID, "pid", s.pid, "error", err)
			}
			return
		}
	}
}

func (s *Session) output(p []byte) {
	s.mu.Lock()
	s.ring.write(p)
	marks := s.scan.feed(p)
	s.lastOutput = time.Now()
	for _, m := range marks {
		switch {
		case m.kind == 'C':
			s.ran, s.failed = true, 0
		case m.kind == 'D' && s.ran:
			s.ran, s.failed = false, m.code
		}
	}
	s.broadcast(frame{data: p})
	s.mu.Unlock()

	for _, m := range marks {
		switch m.kind {
		case 'A':
			s.promptOnce.Do(func() { close(s.prompt) })
		case 'q':
			select {
			case s.input <- da1Reply:
			default:
			}
		}
	}
	s.watchEcho()
}

func (s *Session) broadcast(f frame) {
	for c := range s.clients {
		if !c.send(f) {
			delete(s.clients, c)
			slog.Warn("terminals: dropped a slow client", "session", s.ID)
		}
	}
}

func (s *Session) writeLoop() {
	defer recoverPanic("write", s.ID)

	for {
		select {
		case p := <-s.input:
			if _, err := s.ptmx.Write(p); err != nil {
				if !endOfOutput(err) {
					slog.Warn("terminals: PTY write failed", "session", s.ID, "pid", s.pid, "error", err)
				}
				return
			}
		case <-s.done:
			return
		}
	}
}

func (s *Session) wait(readDone <-chan struct{}) {
	defer recoverPanic("wait", s.ID)

	_ = s.cmd.Wait()
	code := exitCode(s.cmd.ProcessState)
	select {
	case <-readDone:
	case <-time.After(drainTimeout):
	}
	_ = s.ptmx.Close()

	s.mu.Lock()
	s.exited, s.exitCode = true, code
	if s.echoTimer != nil {
		s.echoTimer.Stop()
	}
	s.broadcast(control(map[string]any{"t": "exit", "code": code}))
	s.mu.Unlock()
	close(s.done)

	slog.Info("terminals: session exited", "session", s.ID, "pid", s.pid, "code", code)
}

func (s *Session) typeWhenReady(command string, marks bool) {
	defer recoverPanic("type", s.ID)

	deadline := time.After(3 * time.Second)
	if marks {
		select {
		case <-s.prompt:
		case <-deadline:
			slog.Warn("terminals: shell integration inactive", "session", s.ID, "pid", s.pid)
		case <-s.done:
			return
		}
	} else if !s.waitQuiet(deadline) {
		return
	}

	if err := s.Write(context.Background(), []byte(command+"\r")); err != nil {
		slog.Warn("terminals: cannot type the shortcut command", "session", s.ID, "error", err)
	}
}

func (s *Session) waitQuiet(deadline <-chan time.Time) bool {
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()

	for {
		select {
		case <-deadline:
			return true
		case <-s.done:
			return false
		case <-tick.C:
			s.mu.Lock()
			last := s.lastOutput
			s.mu.Unlock()
			if !last.IsZero() && time.Since(last) >= 300*time.Millisecond {
				return true
			}
		}
	}
}

func control(v map[string]any) frame {
	data, _ := json.Marshal(v)

	return frame{text: true, data: data}
}

func exitCode(state *os.ProcessState) int {
	if state == nil {
		return -1
	}
	if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}

	return state.ExitCode()
}

func endOfOutput(err error) bool {
	return errors.Is(err, io.EOF) || errors.Is(err, syscall.EIO) || errors.Is(err, os.ErrClosed)
}

func recoverPanic(where, id string) {
	if r := recover(); r != nil {
		slog.Error("terminals: goroutine panicked", "where", where, "session", id, "panic", r, "stack", string(debug.Stack()))
	}
}
