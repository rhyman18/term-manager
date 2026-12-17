package actions

import (
	"context"
	"log/slog"

	"app/store"
	"app/terminals"
)

func launch(ctx context.Context, sessions *terminals.Manager, row store.TerminalSession) error {
	_, err := sessions.Spawn(terminals.Spec{ID: row.ID, Command: row.Command, Dir: row.Cwd, Env: row.Env.V})
	if err != nil {
		slog.ErrorContext(ctx, "sessions: cannot start", "session", row.ID, "shortcut", row.ShortcutID, "error", err)
	}

	return err
}

func fromShortcut(id string, shortcut store.Shortcut, workspaceID *int64) store.TerminalSession {
	return store.TerminalSession{
		ID:          id,
		ShortcutID:  &shortcut.ID,
		WorkspaceID: workspaceID,
		Name:        shortcut.Name,
		Command:     shortcut.Command,
		Cwd:         shortcut.Cwd,
		Env:         shortcut.Env,
	}
}
