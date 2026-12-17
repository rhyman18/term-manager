package store

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type Workspace struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Sort        int64      `json:"sort"`
	DeletedAt   *time.Time `json:"deleted_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	ShortcutIDs []int64    `json:"shortcut_ids" db:"-"`
}

type member struct {
	WorkspaceID int64
	ShortcutID  int64
}

const workspaceColumns = "id, name, sort, deleted_at, created_at, updated_at"

func Workspaces(ctx context.Context) ([]Workspace, error) {
	return withMembers(ctx, "select "+workspaceColumns+" from workspaces where deleted_at is null order by sort, name")
}

func DeletedWorkspaces(ctx context.Context) ([]Workspace, error) {
	return withMembers(ctx, "select "+workspaceColumns+" from workspaces where deleted_at is not null order by deleted_at desc")
}

func FindWorkspace(ctx context.Context, id int64) (Workspace, error) {
	workspaces, err := withMembers(ctx, "select "+workspaceColumns+" from workspaces where id = ? and deleted_at is null", id)
	if err != nil {
		return Workspace{}, err
	}
	if len(workspaces) == 0 {
		return Workspace{}, &db.NotFoundError{Table: "workspaces"}
	}

	return workspaces[0], nil
}

func WorkspaceShortcuts(ctx context.Context, id int64) ([]Shortcut, error) {
	return db.Select[Shortcut](ctx,
		`select s.id, s.group_id, s.name, s.command, s.cwd, s.env, s.keywords, s.favorite, s.sort, s.last_used_at, s.deleted_at, s.created_at, s.updated_at
		from workspace_shortcuts m join shortcuts s on s.id = m.shortcut_id
		where m.workspace_id = ? and s.deleted_at is null order by m.position`, id)
}

func CreateWorkspace(ctx context.Context, name string, shortcutIDs []int64) (Workspace, error) {
	id, err := db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		now := date.Now(ctx)
		id, err := db.SelectOne[int64](ctx,
			"insert into workspaces (name, sort, created_at, updated_at) values (?, (select coalesce(max(sort), -1) + 1 from workspaces), ?, ?) returning id",
			name, now, now)
		if err != nil {
			return 0, err
		}

		return id, setMembers(ctx, id, shortcutIDs)
	})
	if err != nil {
		return Workspace{}, err
	}

	return FindWorkspace(ctx, id)
}

func UpdateWorkspace(ctx context.Context, id int64, name string, sort *int64, shortcutIDs []int64) (Workspace, error) {
	if _, err := FindWorkspace(ctx, id); err != nil {
		return Workspace{}, err
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "update workspaces set name = ?, sort = coalesce(?, sort), updated_at = ? where id = ?", name, sort, date.Now(ctx), id); err != nil {
			return err
		}

		return setMembers(ctx, id, shortcutIDs)
	})
	if err != nil {
		return Workspace{}, err
	}

	return FindWorkspace(ctx, id)
}

func SoftDeleteWorkspace(ctx context.Context, id int64) error {
	if _, err := FindWorkspace(ctx, id); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "update workspaces set deleted_at = ? where id = ?", date.Now(ctx), id)

	return err
}

func RestoreWorkspace(ctx context.Context, id int64) (Workspace, error) {
	if _, err := db.Exec(ctx, "update workspaces set deleted_at = null, updated_at = ? where id = ?", date.Now(ctx), id); err != nil {
		return Workspace{}, err
	}

	return FindWorkspace(ctx, id)
}

func setMembers(ctx context.Context, id int64, shortcutIDs []int64) error {
	if _, err := db.Exec(ctx, "delete from workspace_shortcuts where workspace_id = ? and shortcut_id in (select id from shortcuts where deleted_at is null)", id); err != nil {
		return err
	}
	if len(shortcutIDs) == 0 {
		return nil
	}

	rows := make([]db.Values, len(shortcutIDs))
	for i, shortcutID := range shortcutIDs {
		rows[i] = db.Values{"workspace_id": id, "shortcut_id": shortcutID, "position": i}
	}
	_, err := db.Exec(ctx, "insert into workspace_shortcuts (workspace_id, shortcut_id, position) values ?", db.Rows(rows, "workspace_id", "shortcut_id", "position"))

	return err
}

func withMembers(ctx context.Context, query string, args ...any) ([]Workspace, error) {
	workspaces, err := db.Select[Workspace](ctx, query, args...)
	if err != nil || len(workspaces) == 0 {
		return workspaces, err
	}

	ids := make([]int64, len(workspaces))
	for i, w := range workspaces {
		ids[i] = w.ID
	}
	members, err := db.Select[member](ctx,
		`select m.workspace_id, m.shortcut_id from workspace_shortcuts m join shortcuts s on s.id = m.shortcut_id
		where m.workspace_id in (?) and s.deleted_at is null order by m.workspace_id, m.position`, db.In(ids))
	if err != nil {
		return nil, err
	}

	byWorkspace := map[int64][]int64{}
	for _, m := range members {
		byWorkspace[m.WorkspaceID] = append(byWorkspace[m.WorkspaceID], m.ShortcutID)
	}
	for i := range workspaces {
		workspaces[i].ShortcutIDs = byWorkspace[workspaces[i].ID]
		if workspaces[i].ShortcutIDs == nil {
			workspaces[i].ShortcutIDs = []int64{}
		}
	}

	return workspaces, nil
}
