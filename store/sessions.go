package store

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type TerminalSession struct {
	ID          string                     `json:"id"`
	ShortcutID  *int64                     `json:"shortcut_id"`
	WorkspaceID *int64                     `json:"workspace_id"`
	Name        string                     `json:"name"`
	Command     string                     `json:"command"`
	Cwd         string                     `json:"cwd"`
	Env         db.JSON[map[string]string] `json:"-"`
	Position    int64                      `json:"position"`
	StartedAt   time.Time                  `json:"started_at"`
	Alive       bool                       `json:"alive" db:"-"`
	Stopped     bool                       `json:"stopped" db:"-"`
}

const sessionColumns = "id, shortcut_id, workspace_id, name, command, cwd, env, position, started_at"

func TerminalSessions(ctx context.Context) ([]TerminalSession, error) {
	return db.Select[TerminalSession](ctx, "select "+sessionColumns+" from terminal_sessions order by position, started_at")
}

func FindTerminalSession(ctx context.Context, id string) (TerminalSession, error) {
	return db.SelectOne[TerminalSession](ctx, "select "+sessionColumns+" from terminal_sessions where id = ?", id)
}

func InsertTerminalSession(ctx context.Context, s TerminalSession) (TerminalSession, error) {
	s.StartedAt = date.Now(ctx)
	if _, err := db.Exec(ctx,
		`insert into terminal_sessions (id, shortcut_id, workspace_id, name, command, cwd, env, position, started_at)
		values (?, ?, ?, ?, ?, ?, ?, (select coalesce(max(position), -1) + 1 from terminal_sessions), ?)`,
		s.ID, s.ShortcutID, s.WorkspaceID, s.Name, s.Command, s.Cwd, envJSON(s.Env.V), s.StartedAt); err != nil {
		return TerminalSession{}, err
	}

	return FindTerminalSession(ctx, s.ID)
}

func FindTerminalSessions(ctx context.Context, ids []string) ([]TerminalSession, error) {
	return db.Select[TerminalSession](ctx, "select "+sessionColumns+" from terminal_sessions where id in (?) order by position, started_at", db.In(ids))
}

func UpdateTerminalSession(ctx context.Context, id, name string, setWorkspace bool, workspaceID *int64) (TerminalSession, error) {
	if _, err := FindTerminalSession(ctx, id); err != nil {
		return TerminalSession{}, err
	}
	if _, err := db.Exec(ctx,
		"update terminal_sessions set name = coalesce(nullif(?, ''), name), workspace_id = case when ? then ? else workspace_id end where id = ?",
		name, setWorkspace, workspaceID, id); err != nil {
		return TerminalSession{}, err
	}

	return FindTerminalSession(ctx, id)
}

func RestartedTerminalSession(ctx context.Context, id string) error {
	_, err := db.Exec(ctx, "update terminal_sessions set started_at = ? where id = ?", date.Now(ctx), id)

	return err
}

func OrderTerminalSessions(ctx context.Context, ids []string) error {
	args := make([]any, 0, len(ids)*2+1)
	for i, id := range ids {
		args = append(args, id, i)
	}
	args = append(args, db.In(ids))
	_, err := db.Exec(ctx, "update terminal_sessions set position = case id"+strings.Repeat(" when ? then ?", len(ids))+" end where id in (?)", args...)

	return err
}

func DeleteTerminalSessions(ctx context.Context, ids []string) error {
	_, err := db.Exec(ctx, "delete from terminal_sessions where id in (?)", db.In(ids))

	return err
}

func DetachWorkspace(ctx context.Context, workspaceID int64) error {
	_, err := db.Exec(ctx, "update terminal_sessions set workspace_id = null where workspace_id = ?", workspaceID)

	return err
}
