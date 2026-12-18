package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/access"
	"app/bootstrap"
	"app/terminals"
)

//go:embed .env.example
var envExample []byte

func main() {
	// NOTE: laravel.Run exports .env (APP_KEY included) into the process
	// environment, so session shells get this earlier snapshot instead.
	base := os.Environ()

	if os.Geteuid() == 0 {
		fail("refusing to run as root; every session would be a root shell")
	}

	enterInstallDir()
	root := config.Root()
	if !installDir(root) {
		fail("cannot find Term Manager's files in " + root + "; run the term-manager binary that ./install.sh built")
	}

	dir, err := bootstrap.DataDir()
	if err != nil {
		fail(err)
	}
	if err := bootstrap.EnsureEnv(root, envExample); err != nil {
		fail(err)
	}

	access.LaunchEnv = base
	sessions := terminals.NewManager(base, filepath.Join(dir, "shell"))
	options := bootstrap.Options(sessions)

	switch command(os.Args[1:]) {
	case "serve":
		if !built(root) {
			fail("the app is not built yet; run ./install.sh first")
		}
		running, err := bootstrap.AlreadyRunning(options)
		if err != nil {
			fail(err)
		}
		if running {
			// NOTE: a service (no terminal) fails so launchd and systemd retry until the port is free.
			if !access.FromTerminal() {
				os.Exit(1)
			}
			return
		}
		if err := bootstrap.PrepareDatabase(options, true); err != nil {
			// NOTE: a service exits 0 on a failed migration so launchd and systemd do not
			// rerun it, and its backup, every few seconds; the error stays in the log.
			if !access.FromTerminal() {
				fmt.Fprintln(os.Stderr, "term-manager:", err)
				os.Exit(0)
			}
			fail(err)
		}
	case "migrate":
		err = bootstrap.PrepareDatabase(options, false)
	case "token":
		err = bootstrap.PrepareDatabase(options, true)
	}
	if err != nil {
		fail(err)
	}

	laravel.Run(options)
	sessions.Shutdown()
}

// NOTE: mirrors the framework's commandName: help anywhere wins, only global
// flags may come before the command, and anything else runs serve.
func command(args []string) string {
	if slices.ContainsFunc(args, func(arg string) bool { return arg == "-h" || arg == "-help" || arg == "--help" }) {
		return "help"
	}
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return arg
		}
		name, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-"), "=")
		if !slices.Contains([]string{"q", "quiet", "v", "vv", "vvv", "verbose", "n", "no-interaction"}, name) {
			break
		}
	}

	return "serve"
}

// NOTE: the binary works from its own folder, so starting it by full path or
// through a symlink finds .env and public/ and never writes .env elsewhere.
func enterInstallDir() {
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil {
		return
	}
	if dir := filepath.Dir(exe); installDir(dir) {
		_ = os.Chdir(dir)
	}
}

func installDir(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "deploy", "term-manager.plist"))

	return err == nil
}

func built(root string) bool {
	for _, path := range []string{"public/build/manifest.json", "public/hot"} {
		if _, err := os.Stat(filepath.Join(root, path)); err == nil {
			return true
		}
	}

	return false
}

func fail(err any) {
	fmt.Fprintln(os.Stderr, "term-manager:", err)
	os.Exit(1)
}
