package backup

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

const (
	keep   = 14
	prefix = "term-manager-"
	suffix = ".sqlite"
)

// NOTE: checking hourly for today's file makes the backup daily without
// remembering when the last one ran, and covers a server that was off.
var Tick = laravel.Tick{
	Name:        "backup",
	Every:       time.Hour,
	Immediately: true,
	When:        func(host laravel.Host) bool { return host.IsServer() },
	Run:         Run,
}

func Run(ctx context.Context) error {
	return write(ctx, prefix+date.Now(ctx).Format("2006-01-02")+suffix)
}

// NOTE: one copy per day and first pending migration, so a start that fails
// and retries reuses it instead of pushing daily backups out of the 14 kept;
// work done between the failed and the next start that day is not in it.
func BeforeMigrate(ctx context.Context, migration string) error {
	return write(ctx, prefix+date.Now(ctx).Format("2006-01-02")+"-before-"+migration+suffix)
}

func write(ctx context.Context, name string) error {
	database, ok := strings.CutPrefix(config.From(ctx).Database.URL, "sqlite://")
	if !ok || database == "" {
		return nil
	}

	dir := filepath.Join(filepath.Dir(database), "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("backup: %w", err)
	}

	target := filepath.Join(dir, name)
	if _, err := os.Stat(target); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	if _, err := db.Exec(ctx, "vacuum into ?", target); err != nil {
		_ = os.Remove(target)
		return fmt.Errorf("backup: %w", err)
	}
	if err := os.Chmod(target, 0o600); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	slog.InfoContext(ctx, "backup: written", "file", target)

	return prune(ctx, dir)
}

func prune(ctx context.Context, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}

	var names []string
	for _, entry := range entries {
		if name := entry.Name(); strings.HasPrefix(name, prefix) && strings.HasSuffix(name, suffix) {
			names = append(names, name)
		}
	}
	slices.Sort(names)

	for _, name := range names[:max(len(names)-keep, 0)] {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			return fmt.Errorf("backup: %w", err)
		}
		slog.InfoContext(ctx, "backup: removed old copy", "file", name)
	}

	return nil
}
