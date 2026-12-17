//go:build darwin || linux

package terminals

import (
	"slices"
	"testing"
)

func TestCleanEnvDropsTheOuterTerminal(t *testing.T) {
	env := cleanEnv([]string{
		"HOME=/home/me", "PATH=/usr/bin", "SSH_AUTH_SOCK=/tmp/agent", "DISPLAY=:0",
		"TERM=dumb", "TERM_PROGRAM=Apple_Terminal", "TERM_PROGRAM_VERSION=455", "ITERM_SESSION_ID=x",
		"TMUX=/tmp/tmux", "VSCODE_PID=1", "INVOCATION_ID=abc", "LISTEN_FDS=3", "COLUMNS=80",
		"TERM_MANAGER_USER_ZDOTDIR=/x", "LANG=", "noequals",
	})

	for _, want := range []string{"HOME=/home/me", "PATH=/usr/bin", "SSH_AUTH_SOCK=/tmp/agent", "DISPLAY=:0", "TERM=xterm-256color", "COLORTERM=truecolor", "TERM_PROGRAM=term-manager", "LANG=" + defaultLocale()} {
		if !slices.Contains(env, want) {
			t.Errorf("env lacks %q", want)
		}
	}
	for _, gone := range []string{"TERM=dumb", "TERM_PROGRAM=Apple_Terminal", "TERM_PROGRAM_VERSION=455", "ITERM_SESSION_ID=x", "TMUX=/tmp/tmux", "VSCODE_PID=1", "INVOCATION_ID=abc", "LISTEN_FDS=3", "COLUMNS=80", "TERM_MANAGER_USER_ZDOTDIR=/x", "noequals"} {
		if slices.Contains(env, gone) {
			t.Errorf("env keeps %q", gone)
		}
	}
}

func TestCleanEnvKeepsTheUserLocale(t *testing.T) {
	env := cleanEnv([]string{"LC_ALL=id_ID.UTF-8"})

	if slices.ContainsFunc(env, func(pair string) bool { return len(pair) > 5 && pair[:5] == "LANG=" }) {
		t.Fatalf("LANG added although LC_ALL is set: %v", env)
	}
}

func TestWithEnvReplacesValues(t *testing.T) {
	env := withEnv([]string{"A=1", "B=2"}, map[string]string{"A": "3"})

	if envValue(env, "A") != "3" || envValue(env, "B") != "2" || len(env) != 2 {
		t.Fatalf("env = %v", env)
	}
}

func TestPasswdShell(t *testing.T) {
	tests := map[string]string{
		"me:x:1000:1000:Me,,,:/home/me:/usr/bin/fish\n": "/usr/bin/fish",
		"me:x:1000:1000::/home/me:":                     "",
		"broken line":                                   "",
	}
	for line, want := range tests {
		if got := passwdShell(line); got != want {
			t.Errorf("passwdShell(%q) = %q, want %q", line, got, want)
		}
	}
}

func TestHangupTargetsNeverSignalGroupZeroOrOne(t *testing.T) {
	tests := []struct {
		pgrp, pid int
		want      []int
	}{
		{0, 500, []int{-500}},
		{1, 500, []int{-500}},
		{500, 500, []int{-500}},
		{612, 500, []int{-612, -500}},
	}
	for _, tt := range tests {
		if got := hangupTargets(tt.pgrp, tt.pid); !slices.Equal(got, tt.want) {
			t.Errorf("hangupTargets(%d, %d) = %v, want %v", tt.pgrp, tt.pid, got, tt.want)
		}
	}
}

func TestClampSize(t *testing.T) {
	if c, r := clampSize(0, 9999); c != minCols || r != maxRows {
		t.Fatalf("clampSize = %d×%d", c, r)
	}
}
