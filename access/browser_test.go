package access

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTheBrowserGetsTheEnvironmentFromBeforeDotEnv(t *testing.T) {
	t.Setenv("APP_KEY", "base64:secret")
	t.Setenv("DISPLAY", ":0")
	t.Setenv("INVOCATION_ID", "")
	previous := LaunchEnv
	LaunchEnv = []string{"PATH=/usr/bin", "DISPLAY=:0", "KDE_FULL_SESSION=true"}
	t.Cleanup(func() { LaunchEnv = previous })

	cmd, err := launcher("http://127.0.0.1:7790/")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cmd.Env, LaunchEnv) {
		t.Errorf("launcher env = %q, want %q", cmd.Env, LaunchEnv)
	}

	LaunchEnv = nil
	if cmd, err = launcher("http://127.0.0.1:7790/"); err != nil || cmd.Env == nil {
		t.Errorf("launcher env = %q, %v; want empty, not this process's environment", cmd.Env, err)
	}
}

func TestUnderSystemdTheLinkStaysOutOfTheJournal(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "systemd-run"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("INVOCATION_ID", "abc")
	t.Setenv("DISPLAY", ":0")

	url := "http://127.0.0.1:7790/auth?t=secret"
	cmd, err := launcher(url)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(cmd.Path) != "systemd-run" || !slices.Contains(cmd.Args, "--description=Term Manager browser") {
		t.Fatalf("launcher = %q, want systemd-run with a fixed description", cmd.Args)
	}
	for _, arg := range cmd.Args[:len(cmd.Args)-1] {
		if strings.Contains(arg, "secret") {
			t.Errorf("argument %q carries the link; only the URL argument may", arg)
		}
	}
}
