package access

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
)

var errNoDesktop = errors.New("no desktop session (DISPLAY and WAYLAND_DISPLAY are empty)")

// NOTE: laravel.Run exports .env (APP_KEY included) into this process, so the
// launcher, and a browser it may start, get the environment main saw before.
var LaunchEnv []string

// NOTE: a variable so tests can stand in for the desktop.
var OpenBrowser = func(url string) error {
	cmd, err := launcher(url)
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	// NOTE: xdg-open can stay in the foreground while it starts the browser,
	// so a launcher still running after 3 s counts as opened; Wait still reaps it.
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(3 * time.Second):
		return nil
	}
}

func launcher(url string) (*exec.Cmd, error) {
	name, args, err := opener(url)
	if err != nil {
		return nil, err
	}
	// NOTE: under systemd a browser the launcher starts would stay in the
	// service's cgroup and die when Term Manager stops; a scope of its own keeps it.
	if os.Getenv("INVOCATION_ID") != "" {
		if scope, err := exec.LookPath("systemd-run"); err == nil {
			// NOTE: without a description systemd-run logs the command line, link included, to the journal.
			name, args = scope, append([]string{"--user", "--scope", "--quiet", "--collect", "--description=Term Manager browser", name}, args...)
		}
	}

	cmd := exec.Command(name, args...)
	cmd.Env = append([]string{}, LaunchEnv...)
	cmd.Dir = "/"
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	return cmd, nil
}

func opener(url string) (string, []string, error) {
	if runtime.GOOS == "darwin" {
		return "/usr/bin/open", []string{url}, nil
	}

	if isWSL() {
		// NOTE: rundll32 hands the URL to Windows without cmd.exe, which would
		// split it at & and needs no wslu package.
		rundll, err := exec.LookPath("rundll32.exe")
		if err != nil {
			rundll = "/mnt/c/Windows/System32/rundll32.exe"
		}
		return rundll, []string{"url.dll,FileProtocolHandler", url}, nil
	}

	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return "", nil, errNoDesktop
	}

	return "xdg-open", []string{url}, nil
}
