package bootstrap

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

const absoluteSQLite = "sqlite://"

func DataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot find the home directory: %w", err)
	}

	dir := filepath.Join(home, ".term-manager")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("cannot create %s: %w", dir, err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return "", fmt.Errorf("cannot restrict %s: %w", dir, err)
	}

	return dir, nil
}

func databaseURL(url string) string {
	if url == "" {
		dir, err := DataDir()
		if err != nil {
			slog.Error("database: no data directory", "error", err)
			return url
		}

		url = absoluteSQLite + filepath.Join(dir, "term-manager.sqlite")
	}

	if path, ok := strings.CutPrefix(url, absoluteSQLite); ok {
		restrictFile(path)
	}

	return url
}

func restrictFile(path string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		slog.Error("database: cannot create the directory of DATABASE_URL", "path", path, "error", err)
		return
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0o600)
	if err != nil {
		slog.Error("database: cannot open the database file", "path", path, "error", err)
		return
	}
	file.Close()

	if err := os.Chmod(path, 0o600); err != nil {
		slog.Error("database: cannot restrict the database file", "path", path, "error", err)
	}
}
