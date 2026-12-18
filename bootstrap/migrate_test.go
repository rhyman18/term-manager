package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"

	"app/database/migrations"
	"app/terminals"
)

func TestPrepareDatabaseMigratesANewDatabaseWithoutABackup(t *testing.T) {
	dir := t.TempDir()
	options := fileOptions(t, dir)

	if err := PrepareDatabase(options, true); err != nil {
		t.Fatal(err)
	}

	if pending := pendingMigrations(t, options); pending != 0 {
		t.Errorf("%d migrations still pending", pending)
	}
	if _, err := os.Stat(filepath.Join(dir, "backups")); !os.IsNotExist(err) {
		t.Errorf("a new database was backed up (%v)", err)
	}
}

func TestPrepareDatabaseBacksUpBeforeAnUpdate(t *testing.T) {
	dir := t.TempDir()
	older := fileOptions(t, dir)
	older.Migrations = migrations.All[:2]
	if err := PrepareDatabase(older, true); err != nil {
		t.Fatal(err)
	}

	options := fileOptions(t, dir)
	if err := PrepareDatabase(options, false); err != nil {
		t.Fatal(err)
	}
	if pending := pendingMigrations(t, options); pending != len(migrations.All)-2 {
		t.Errorf("backing up alone ran migrations: %d pending", pending)
	}
	if got := backups(t, dir); len(got) != 1 {
		t.Fatalf("backups = %q, want one", got)
	}

	if err := PrepareDatabase(options, true); err != nil {
		t.Fatal(err)
	}
	if pending := pendingMigrations(t, options); pending != 0 {
		t.Errorf("%d migrations still pending", pending)
	}
	got := backups(t, dir)
	if len(got) != 1 || !strings.Contains(got[0], "-before-"+migrations.All[2].Name) {
		t.Errorf("backups = %q, want the one copy taken before %s", got, migrations.All[2].Name)
	}
}

func fileOptions(t *testing.T, dir string) laravel.Options {
	t.Helper()
	sessions := terminals.NewManager([]string{"HOME=" + dir, "SHELL=/bin/sh"}, filepath.Join(dir, "shell"))
	t.Cleanup(sessions.Shutdown)

	options := Options(sessions)
	options.Env = config.NewEnv(map[string]string{
		"APP_ENV":          "testing",
		"DATABASE_URL":     "sqlite://" + filepath.Join(dir, "term-manager.sqlite"),
		"CACHE_STORE":      "memory",
		"QUEUE_CONNECTION": "sync",
		"SESSION_DRIVER":   "memory",
	})

	return options
}

func pendingMigrations(t *testing.T, options laravel.Options) int {
	t.Helper()
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	ctx := app.Context(t.Context())
	statuses, err := db.Migrator{DB: db.From(ctx), Migrations: migrations.All}.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pending := 0
	for _, status := range statuses {
		if status.Batch == 0 {
			pending++
		}
	}

	return pending
}

func backups(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, "backups"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}
