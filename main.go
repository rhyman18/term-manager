package main

import (
	"fmt"
	"os"
	"path/filepath"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/terminals"
)

func main() {
	// NOTE: laravel.Run exports .env (APP_KEY included) into the process
	// environment, so session shells get this earlier snapshot instead.
	base := os.Environ()

	if os.Geteuid() == 0 {
		fmt.Fprintln(os.Stderr, "term-manager: refusing to run as root; every session would be a root shell")
		os.Exit(1)
	}

	dir, err := bootstrap.DataDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "term-manager:", err)
		os.Exit(1)
	}

	sessions := terminals.NewManager(base, filepath.Join(dir, "shell"))
	laravel.Run(bootstrap.Options(sessions))
	sessions.Shutdown()
}
