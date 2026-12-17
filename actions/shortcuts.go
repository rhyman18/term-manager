package actions

import (
	"context"

	"go.laravel.com/db"

	"app/store"
)

func BulkShortcuts(ctx context.Context, action string, ids []int64, groupID *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		switch action {
		case "favorite", "unfavorite":
			return store.SetFavorite(ctx, ids, action == "favorite")
		case "move":
			return store.MoveShortcuts(ctx, ids, groupID)
		default:
			_, err := store.SoftDeleteShortcuts(ctx, ids)
			return err
		}
	})
}
