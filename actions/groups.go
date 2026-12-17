package actions

import (
	"context"

	"go.laravel.com/db"

	"app/store"
)

func DeleteGroup(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := store.SoftDeleteGroup(ctx, id); err != nil {
			return err
		}

		return store.UngroupShortcuts(ctx, id)
	})
}
