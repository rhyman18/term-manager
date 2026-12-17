package feature_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/tests"
)

func TestTheBackupTickCopiesTheDatabaseOncePerDay(t *testing.T) {
	dir := t.TempDir()
	client := tests.WithDatabaseFile(t, filepath.Join(dir, "term-manager.sqlite"))
	backups := filepath.Join(dir, "backups")
	if err := os.MkdirAll(backups, 0o700); err != nil {
		t.Fatal(err)
	}
	for day := range 15 {
		old := filepath.Join(backups, "term-manager-2020-01-"+time.Date(2020, 1, day+1, 0, 0, 0, 0, time.UTC).Format("02")+".sqlite")
		if err := os.WriteFile(old, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := client.Tick("backup"); err != nil {
		t.Fatal(err)
	}
	if err := client.Tick("backup"); err != nil {
		t.Fatal(err)
	}

	entries, _ := os.ReadDir(backups)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	today := "term-manager-" + date.Now(client.Context()).Format("2006-01-02") + ".sqlite"
	if len(names) != 14 || !slices.Contains(names, today) || slices.Contains(names, "term-manager-2020-01-02.sqlite") {
		t.Fatalf("backups = %v", names)
	}

	info, err := os.Stat(filepath.Join(backups, today))
	if err != nil || info.Size() == 0 || info.Mode().Perm() != 0o600 {
		t.Fatalf("today's backup: %v, %v", info, err)
	}
}
