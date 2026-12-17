package store

import (
	"context"

	"go.laravel.com/db"
)

func EnsureSetting(ctx context.Context, key, value string) (string, error) {
	if _, err := db.Exec(ctx, "insert into settings (key, value) values (?, ?) on conflict (key) do nothing", key, value); err != nil {
		return "", err
	}

	return db.SelectOne[string](ctx, "select value from settings where key = ?", key)
}
