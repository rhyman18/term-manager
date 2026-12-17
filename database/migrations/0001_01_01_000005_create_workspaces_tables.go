package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkspacesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "workspaces", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(80)
		table.Integer("sort").Default(0)
		table.SoftDeletes()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "workspace_shortcuts", func(table *schema.Blueprint) {
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("shortcut_id").Constrained().CascadeOnDelete()
		table.Integer("position")

		table.Index("workspace_id", "position")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "terminal_sessions", func(table *schema.Blueprint) {
		table.String("id").Length(36).Primary()
		table.ForeignID("shortcut_id").Nullable().References("shortcuts").NullOnDelete()
		table.ForeignID("workspace_id").Nullable().References("workspaces").NullOnDelete()
		table.String("name").Length(80)
		table.Text("command")
		table.Text("cwd")
		table.Text("env")
		table.Integer("position").Default(0)
		table.Timestamp("started_at")

		table.Index("workspace_id")
	})
}
