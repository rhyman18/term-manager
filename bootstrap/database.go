package bootstrap

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

const absoluteSQLite = "sqlite://"

func databaseURL(url string) string {
	if url == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			slog.Error("database: cannot find the home directory", "error", err)
			return url
		}

		dir := filepath.Join(home, ".term-manager")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			slog.Error("database: cannot create the data directory", "dir", dir, "error", err)
			return url
		}
		if err := os.Chmod(dir, 0o700); err != nil {
			slog.Error("database: cannot restrict the data directory", "dir", dir, "error", err)
		}

		url = absoluteSQLite + filepath.Join(dir, "term-manager.sqlite")
	}

	if path, ok := strings.CutPrefix(url, absoluteSQLite); ok {
		restrictFile(path)
	}

	return url
}

func restrictFile(path string) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0o600)
	if errors.Is(err, fs.ErrNotExist) {
		slog.Error("database: the directory of DATABASE_URL does not exist", "path", path)
		return
	}
	if err != nil {
		slog.Error("database: cannot open the database file", "path", path, "error", err)
		return
	}
	file.Close()

	if err := os.Chmod(path, 0o600); err != nil {
		slog.Error("database: cannot restrict the database file", "path", path, "error", err)
	}
}
