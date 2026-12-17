//go:build darwin || linux

package terminals

import (
	"runtime"
	"slices"
	"strings"
)

var droppedEnv = []string{
	"VTE_VERSION", "GNOME_TERMINAL_SCREEN", "GNOME_TERMINAL_SERVICE", "WINDOWID", "TERM_SESSION_ID",
	"TILIX_ID", "COLORFGBG", "TERMINFO", "GPG_TTY", "SSH_TTY", "DESKTOP_STARTUP_ID", "XDG_ACTIVATION_TOKEN",
	"NVIM", "VIM", "VIMRUNTIME", "MYVIMRC", "INSIDE_EMACS", "STY", "WINDOW", "WT_SESSION", "WT_PROFILE_ID",
	"COLUMNS", "LINES", "OLDPWD", "INVOCATION_ID", "JOURNAL_STREAM", "MANAGERPID", "SYSTEMD_EXEC_PID",
	"NOTIFY_SOCKET", "XPC_SERVICE_NAME", "XPC_FLAGS", "TERM", "COLORTERM",
}

var droppedPrefixes = []string{
	"TERM_PROGRAM", "ITERM_", "LC_TERMINAL", "TMUX", "VSCODE_", "KONSOLE_", "KITTY_", "ALACRITTY_",
	"WEZTERM_", "TERMINATOR_", "GHOSTTY_", "WARP_", "ZELLIJ", "LISTEN_", "WATCHDOG_", "TERM_MANAGER_",
}

func cleanEnv(base []string) []string {
	env := make([]string, 0, len(base)+6)
	hasLocale := false
	for _, pair := range base {
		name, _, ok := strings.Cut(pair, "=")
		if !ok || slices.Contains(droppedEnv, name) || hasAnyPrefix(name, droppedPrefixes) {
			continue
		}
		if (name == "LANG" || name == "LC_ALL" || name == "LC_CTYPE") && !strings.HasSuffix(pair, "=") {
			hasLocale = true
		}
		env = append(env, pair)
	}

	env = append(env, "TERM=xterm-256color", "COLORTERM=truecolor", "TERM_PROGRAM=term-manager")
	if !hasLocale {
		env = append(env, "LANG="+defaultLocale())
	}

	return env
}

func defaultLocale() string {
	if runtime.GOOS == "darwin" {
		return "en_US.UTF-8"
	}

	return "C.UTF-8"
}

func withEnv(env []string, extra map[string]string) []string {
	for name, value := range extra {
		env = slices.DeleteFunc(env, func(pair string) bool { return strings.HasPrefix(pair, name+"=") })
		env = append(env, name+"="+value)
	}

	return env
}

func envValue(env []string, name string) string {
	for _, pair := range slices.Backward(env) {
		if value, ok := strings.CutPrefix(pair, name+"="); ok {
			return value
		}
	}

	return ""
}

func hasAnyPrefix(s string, prefixes []string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(s, prefix) })
}
