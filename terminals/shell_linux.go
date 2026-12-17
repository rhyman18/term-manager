//go:build linux

package terminals

import (
	"bufio"
	"context"
	"os"
	"strconv"
	"strings"
)

const defaultShell = "/bin/bash"

func accountShell(ctx context.Context, env []string) string {
	uid := strconv.Itoa(os.Getuid())
	if shell := passwdShell(runQuiet(ctx, "getent", "passwd", uid)); shell != "" {
		return shell
	}

	file, err := os.Open("/etc/passwd")
	if err != nil {
		return ""
	}
	defer file.Close()

	lines := bufio.NewScanner(file)
	for lines.Scan() {
		if fields := strings.Split(lines.Text(), ":"); len(fields) == 7 && fields[2] == uid {
			return fields[6]
		}
	}

	return ""
}
