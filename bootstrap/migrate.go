package bootstrap

import (
	"context"
	"fmt"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/db"

	"app/backup"
)

// NOTE: a database that already has data gets a copy before its schema
// changes, so an update that breaks it can be undone from ~/.term-manager/backups.
func PrepareDatabase(options laravel.Options, migrate bool) error {
	app, err := laravel.New(options)
	if err != nil {
		return err
	}
	defer app.Close()

	ctx := app.Context(context.Background())
	migrations, err := laravel.Migrations(options)
	if err != nil {
		return err
	}
	migrator := db.Migrator{DB: db.From(ctx), Migrations: migrations}

	statuses, err := migrator.Status(ctx)
	if err != nil {
		return fmt.Errorf("cannot read the database schema: %w", err)
	}
	pending, applied, first := 0, 0, ""
	for _, status := range statuses {
		switch {
		case !status.Registered:
		case status.Batch == 0:
			if pending == 0 {
				first = status.Name
			}
			pending++
		default:
			applied++
		}
	}
	if pending == 0 {
		return nil
	}

	if applied > 0 {
		if err := backup.BeforeMigrate(ctx, first); err != nil {
			return err
		}
	}
	if !migrate {
		return nil
	}

	ran, err := migrator.Migrate(ctx)
	if err != nil {
		return fmt.Errorf("cannot update the database schema (%d of %d steps done): %w", ran, pending, err)
	}
	slog.InfoContext(ctx, "database: schema updated", "migrations", ran)

	return nil
}
