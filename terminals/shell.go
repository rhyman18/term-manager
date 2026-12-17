//go:build darwin || linux

package terminals

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed all:shell
var integration embed.FS

type shellCommand struct {
	path  string
	args  []string
	env   map[string]string
	marks bool
}

func resolveShell(env []string) string {
	if shell := envValue(env, "SHELL"); usableShell(shell) {
		slog.Info("terminals: login shell", "shell", shell, "source", "SHELL")
		return shell
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if shell := accountShell(ctx, env); usableShell(shell) {
		slog.Info("terminals: login shell", "shell", shell, "source", "account")
		return shell
	}

	for _, shell := range []string{defaultShell, "/bin/sh"} {
		if usableShell(shell) {
			slog.Info("terminals: login shell", "shell", shell, "source", "default")
			return shell
		}
	}

	return "/bin/sh"
}

func usableShell(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	switch filepath.Base(path) {
	case "nologin", "false":
		return false
	}
	info, err := os.Stat(path)

	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}

func passwdShell(line string) string {
	fields := strings.Split(strings.TrimSpace(line), ":")
	if len(fields) != 7 {
		return ""
	}

	return fields[6]
}

func runQuiet(ctx context.Context, name string, args ...string) string {
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return ""
	}

	return string(out)
}

func shellFor(shell, dir string, env []string) shellCommand {
	base := filepath.Base(shell)
	switch base {
	case "zsh":
		extra := map[string]string{"ZDOTDIR": filepath.Join(dir, "zsh")}
		if user := envValue(env, "ZDOTDIR"); user != "" {
			extra["TERM_MANAGER_USER_ZDOTDIR"] = user
		}
		return shellCommand{path: shell, args: []string{"-zsh", "-l"}, env: extra, marks: true}
	case "bash":
		return shellCommand{path: shell, args: []string{"bash", "--init-file", filepath.Join(dir, "bash", "init.bash")}, marks: true}
	case "fish":
		return shellCommand{
			path:  shell,
			args:  []string{"fish", "-l", "--init-command", "source " + quoteFish(filepath.Join(dir, "fish", "init.fish"))},
			marks: true,
		}
	default:
		slog.Info("terminals: no shell integration", "shell", base)
		return shellCommand{path: shell, args: []string{"-" + base}}
	}
}

func quoteFish(s string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), "'", `\'`) + "'"
}

func writeIntegration(dir string) error {
	return fs.WalkDir(integration, "shell", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		target := filepath.Join(dir, strings.TrimPrefix(path, "shell"))
		if entry.IsDir() {
			if err := os.MkdirAll(target, 0o700); err != nil {
				return err
			}
			return os.Chmod(target, 0o700)
		}

		data, err := integration.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o600); err != nil {
			return err
		}

		return os.Chmod(target, 0o600)
	})
}
