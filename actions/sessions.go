package actions

import (
	"context"
	"log/slog"
	"uuid"

	"go.laravel.com/db"

	"app/store"
	"app/terminals"
)

type Relaunch struct {
	ShortcutID  *int64 `json:"shortcut_id"`
	WorkspaceID *int64 `json:"workspace_id"`
	Name        string `json:"name"`
	Command     string `json:"command"`
	Cwd         string `json:"cwd"`
}

func ListSessions(ctx context.Context, sessions *terminals.Manager) ([]store.TerminalSession, error) {
	rows, err := store.TerminalSessions(ctx)
	if err != nil {
		return nil, err
	}

	live := sessions.Live()
	for i := range rows {
		alive, known := live[rows[i].ID]
		rows[i].Alive, rows[i].Stopped = alive, !known
	}

	return rows, nil
}

func StartSession(ctx context.Context, sessions *terminals.Manager, shortcutID, workspaceID *int64) (store.TerminalSession, error) {
	row := store.TerminalSession{ID: uuid.New().String(), WorkspaceID: workspaceID, Name: "Shell"}
	if shortcutID != nil {
		shortcut, err := store.FindShortcut(ctx, *shortcutID)
		if err != nil {
			return store.TerminalSession{}, err
		}
		row = fromShortcut(row.ID, shortcut, workspaceID)
	}

	row, err := db.TransactionValue(ctx, func(ctx context.Context) (store.TerminalSession, error) {
		if shortcutID != nil {
			if err := store.TouchShortcuts(ctx, []int64{*shortcutID}); err != nil {
				return store.TerminalSession{}, err
			}
		}

		return store.InsertTerminalSession(ctx, row)
	})
	if err != nil {
		return store.TerminalSession{}, err
	}

	if err := launch(ctx, sessions, row); err != nil {
		if err := store.DeleteTerminalSessions(ctx, []string{row.ID}); err != nil {
			slog.ErrorContext(ctx, "sessions: cannot remove a session that failed to start", "session", row.ID, "error", err)
		}
		return store.TerminalSession{}, err
	}
	row.Alive = true

	return row, nil
}

func RestartSession(ctx context.Context, sessions *terminals.Manager, id string) (store.TerminalSession, error) {
	row, err := store.FindTerminalSession(ctx, id)
	if err != nil {
		return store.TerminalSession{}, err
	}

	_ = sessions.Kill(id)
	if err := launch(ctx, sessions, row); err != nil {
		return store.TerminalSession{}, err
	}
	if err := store.RestartedTerminalSession(ctx, id); err != nil {
		return store.TerminalSession{}, err
	}
	slog.InfoContext(ctx, "sessions: restarted", "session", id)

	return relisted(ctx, sessions, id)
}

func RestoreSessions(ctx context.Context, sessions *terminals.Manager) ([]store.TerminalSession, error) {
	rows, err := ListSessions(ctx, sessions)
	if err != nil {
		return nil, err
	}

	restored := []store.TerminalSession{}
	for _, row := range rows {
		if row.Alive || launch(ctx, sessions, row) != nil {
			continue
		}
		if err := store.RestartedTerminalSession(ctx, row.ID); err != nil {
			return nil, err
		}
		row.Alive, row.Stopped = true, false
		restored = append(restored, row)
	}
	slog.InfoContext(ctx, "sessions: restored", "count", len(restored))

	return restored, nil
}

func CloseSessions(ctx context.Context, sessions *terminals.Manager, ids []string) ([]string, []Relaunch, error) {
	rows, err := store.FindTerminalSessions(ctx, ids)
	if err != nil {
		return nil, nil, err
	}

	closed := make([]string, len(rows))
	relaunch := make([]Relaunch, len(rows))
	for i, row := range rows {
		closed[i] = row.ID
		relaunch[i] = Relaunch{ShortcutID: row.ShortcutID, WorkspaceID: row.WorkspaceID, Name: row.Name, Command: row.Command, Cwd: row.Cwd}
	}
	if len(closed) == 0 {
		return closed, relaunch, nil
	}

	sessions.KillMany(closed)
	if err := store.DeleteTerminalSessions(ctx, closed); err != nil {
		return nil, nil, err
	}
	slog.InfoContext(ctx, "sessions: closed", "count", len(closed), "ids", closed)

	return closed, relaunch, nil
}

func relisted(ctx context.Context, sessions *terminals.Manager, id string) (store.TerminalSession, error) {
	row, err := store.FindTerminalSession(ctx, id)
	if err != nil {
		return store.TerminalSession{}, err
	}
	row.Alive = sessions.Live()[id]

	return row, nil
}
