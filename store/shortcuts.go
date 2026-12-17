package store

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type Shortcut struct {
	ID         int64                      `json:"id"`
	GroupID    *int64                     `json:"group_id"`
	Name       string                     `json:"name"`
	Command    string                     `json:"command"`
	Cwd        string                     `json:"cwd"`
	Env        db.JSON[map[string]string] `json:"env"`
	Keywords   string                     `json:"keywords"`
	Favorite   bool                       `json:"favorite"`
	Sort       int64                      `json:"sort"`
	LastUsedAt *time.Time                 `json:"last_used_at"`
	DeletedAt  *time.Time                 `json:"deleted_at"`
	CreatedAt  time.Time                  `json:"created_at"`
	UpdatedAt  time.Time                  `json:"updated_at"`
}

type ShortcutFields struct {
	GroupID  *int64
	Name     string
	Command  string
	Cwd      string
	Env      map[string]string
	Keywords string
	Favorite bool
}

type ShortcutPatch struct {
	Favorite *bool
	Sort     *int64
	SetGroup bool
	GroupID  *int64
}

// NOTE: a trashed group keeps its members; they read as ungrouped until the group is restored.
const shortcutSelect = `select s.id, case when g.deleted_at is null then s.group_id end as group_id, s.name, s.command, s.cwd,
	s.env, s.keywords, s.favorite, s.sort, s.last_used_at, s.deleted_at, s.created_at, s.updated_at
	from shortcuts s left join shortcut_groups g on g.id = s.group_id`

func Shortcuts(ctx context.Context) ([]Shortcut, error) {
	return db.Select[Shortcut](ctx, shortcutSelect+" where s.deleted_at is null order by s.favorite desc, s.sort, s.name")
}

func DeletedShortcuts(ctx context.Context) ([]Shortcut, error) {
	return db.Select[Shortcut](ctx, shortcutSelect+" where s.deleted_at is not null order by s.deleted_at desc")
}

func FindShortcut(ctx context.Context, id int64) (Shortcut, error) {
	return db.SelectOne[Shortcut](ctx, shortcutSelect+" where s.id = ? and s.deleted_at is null", id)
}

func CreateShortcut(ctx context.Context, f ShortcutFields) (Shortcut, error) {
	now := date.Now(ctx)
	id, err := db.SelectOne[int64](ctx,
		`insert into shortcuts (group_id, name, command, cwd, env, keywords, favorite, sort, created_at, updated_at)
		values (?, ?, ?, ?, ?, ?, ?, (select coalesce(max(sort), -1) + 1 from shortcuts where group_id is ?), ?, ?) returning id`,
		f.GroupID, f.Name, f.Command, f.Cwd, envJSON(f.Env), f.Keywords, f.Favorite, f.GroupID, now, now)
	if err != nil {
		return Shortcut{}, err
	}

	return FindShortcut(ctx, id)
}

func UpdateShortcut(ctx context.Context, id int64, f ShortcutFields) (Shortcut, error) {
	if _, err := FindShortcut(ctx, id); err != nil {
		return Shortcut{}, err
	}
	if _, err := db.Exec(ctx,
		"update shortcuts set group_id = ?, name = ?, command = ?, cwd = ?, env = ?, keywords = ?, favorite = ?, updated_at = ? where id = ?",
		f.GroupID, f.Name, f.Command, f.Cwd, envJSON(f.Env), f.Keywords, f.Favorite, date.Now(ctx), id); err != nil {
		return Shortcut{}, err
	}

	return FindShortcut(ctx, id)
}

func PatchShortcut(ctx context.Context, id int64, p ShortcutPatch) (Shortcut, error) {
	if _, err := FindShortcut(ctx, id); err != nil {
		return Shortcut{}, err
	}
	if _, err := db.Exec(ctx,
		`update shortcuts set favorite = coalesce(?, favorite), sort = coalesce(?, sort),
		group_id = case when ? then ? else group_id end, updated_at = ? where id = ?`,
		p.Favorite, p.Sort, p.SetGroup, p.GroupID, date.Now(ctx), id); err != nil {
		return Shortcut{}, err
	}

	return FindShortcut(ctx, id)
}

func SetFavorite(ctx context.Context, ids []int64, favorite bool) error {
	_, err := db.Exec(ctx, "update shortcuts set favorite = ?, updated_at = ? where id in (?) and deleted_at is null", favorite, date.Now(ctx), db.In(ids))

	return err
}

func MoveShortcuts(ctx context.Context, ids []int64, groupID *int64) error {
	_, err := db.Exec(ctx, "update shortcuts set group_id = ?, updated_at = ? where id in (?) and deleted_at is null", groupID, date.Now(ctx), db.In(ids))

	return err
}

func SoftDeleteShortcuts(ctx context.Context, ids []int64) (int64, error) {
	result, err := db.Exec(ctx, "update shortcuts set deleted_at = ? where id in (?) and deleted_at is null", date.Now(ctx), db.In(ids))
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func RestoreShortcut(ctx context.Context, id int64) (Shortcut, error) {
	if _, err := db.Exec(ctx, "update shortcuts set deleted_at = null, updated_at = ? where id = ?", date.Now(ctx), id); err != nil {
		return Shortcut{}, err
	}

	return FindShortcut(ctx, id)
}

func TouchShortcuts(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := db.Exec(ctx, "update shortcuts set last_used_at = ? where id in (?)", date.Now(ctx), db.In(ids))

	return err
}

func envJSON(env map[string]string) db.JSON[map[string]string] {
	if env == nil {
		env = map[string]string{}
	}

	return db.NewJSON(env)
}
