//go:build darwin

package terminals

import (
	"context"
	"os/user"
	"strings"
)

const defaultShell = "/bin/zsh"

func accountShell(ctx context.Context, env []string) string {
	name := envValue(env, "USER")
	if name == "" {
		if u, err := user.Current(); err == nil {
			name = u.Username
		}
	}
	if name == "" {
		return ""
	}

	out := runQuiet(ctx, "/usr/bin/dscl", ".", "-read", "/Users/"+name, "UserShell")
	_, shell, _ := strings.Cut(strings.TrimSpace(out), "UserShell:")

	return strings.TrimSpace(shell)
}
