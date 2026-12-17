package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createShortcutsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "shortcut_groups", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(60)
		table.Integer("sort").Default(0)
		table.Boolean("collapsed").Default(false)
		table.SoftDeletes()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "shortcuts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("group_id").Nullable().References("shortcut_groups").NullOnDelete()
		table.String("name").Length(80)
		table.Text("command")
		table.Text("cwd")
		table.Text("env")
		table.String("keywords").Length(512).Default("")
		table.Boolean("favorite").Default(false)
		table.Integer("sort").Default(0)
		table.Timestamp("last_used_at").Nullable()
		table.SoftDeletes()
		table.Timestamps()

		table.Index("deleted_at", "favorite")
		table.Index("group_id", "sort")
		table.Index("last_used_at")
	})
}
