package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDatabaseURLCreatesAPrivateFileInANewDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	path := filepath.Join(dir, "term-manager.sqlite")

	if got := databaseURL(absoluteSQLite + path); got != absoluteSQLite+path {
		t.Fatalf("url changed to %q", got)
	}
	for target, want := range map[string]os.FileMode{dir: 0o700, path: 0o600} {
		info, err := os.Stat(target)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s has mode %o, want %o", target, got, want)
		}
	}
}
