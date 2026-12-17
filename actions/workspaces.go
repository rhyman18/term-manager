package actions

import (
	"context"
	"log/slog"
	"uuid"

	"go.laravel.com/db"

	"app/store"
	"app/terminals"
)

func DeleteWorkspace(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := store.SoftDeleteWorkspace(ctx, id); err != nil {
			return err
		}

		return store.DetachWorkspace(ctx, id)
	})
}

// NOTE: a stopped session of a shortcut restarts in place instead of adding a
// second tile, and running ones are skipped, so opening twice starts nothing.
func OpenWorkspace(ctx context.Context, sessions *terminals.Manager, id int64) ([]store.TerminalSession, error) {
	if _, err := store.FindWorkspace(ctx, id); err != nil {
		return nil, err
	}
	shortcuts, err := store.WorkspaceShortcuts(ctx, id)
	if err != nil {
		return nil, err
	}
	rows, err := store.TerminalSessions(ctx)
	if err != nil {
		return nil, err
	}

	live := sessions.Live()
	running, stopped := map[int64]bool{}, map[int64]store.TerminalSession{}
	for _, row := range rows {
		if row.WorkspaceID == nil || *row.WorkspaceID != id || row.ShortcutID == nil {
			continue
		}
		if live[row.ID] {
			running[*row.ShortcutID] = true
		} else if _, seen := stopped[*row.ShortcutID]; !seen {
			stopped[*row.ShortcutID] = row
		}
	}

	var todo []store.TerminalSession
	var used []int64
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, shortcut := range shortcuts {
			if running[shortcut.ID] {
				continue
			}
			used = append(used, shortcut.ID)
			if row, ok := stopped[shortcut.ID]; ok {
				if err := store.RestartedTerminalSession(ctx, row.ID); err != nil {
					return err
				}
				todo = append(todo, row)
				continue
			}
			row, err := store.InsertTerminalSession(ctx, fromShortcut(uuid.New().String(), shortcut, &id))
			if err != nil {
				return err
			}
			todo = append(todo, row)
		}

		return store.TouchShortcuts(ctx, used)
	})
	if err != nil {
		return nil, err
	}

	started := []store.TerminalSession{}
	for _, row := range todo {
		if launch(ctx, sessions, row) != nil {
			continue
		}
		row.Alive = true
		started = append(started, row)
	}
	slog.InfoContext(ctx, "workspaces: opened", "workspace", id, "started", len(started), "already running", len(running))

	return started, nil
}
