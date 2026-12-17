package store

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type Group struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Sort      int64      `json:"sort"`
	Collapsed bool       `json:"collapsed"`
	DeletedAt *time.Time `json:"deleted_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

const groupColumns = "id, name, sort, collapsed, deleted_at, created_at, updated_at"

func Groups(ctx context.Context) ([]Group, error) {
	return db.Select[Group](ctx, "select "+groupColumns+" from shortcut_groups where deleted_at is null order by sort, name")
}

func DeletedGroups(ctx context.Context) ([]Group, error) {
	return db.Select[Group](ctx, "select "+groupColumns+" from shortcut_groups where deleted_at is not null order by deleted_at desc")
}

func FindGroup(ctx context.Context, id int64) (Group, error) {
	return db.SelectOne[Group](ctx, "select "+groupColumns+" from shortcut_groups where id = ? and deleted_at is null", id)
}

func CreateGroup(ctx context.Context, name string) (Group, error) {
	now := date.Now(ctx)
	id, err := db.SelectOne[int64](ctx,
		"insert into shortcut_groups (name, sort, collapsed, created_at, updated_at) values (?, (select coalesce(max(sort), -1) + 1 from shortcut_groups), false, ?, ?) returning id",
		name, now, now)
	if err != nil {
		return Group{}, err
	}

	return FindGroup(ctx, id)
}

func UpdateGroup(ctx context.Context, id int64, name string, sort *int64, collapsed *bool) (Group, error) {
	if _, err := FindGroup(ctx, id); err != nil {
		return Group{}, err
	}
	if _, err := db.Exec(ctx,
		"update shortcut_groups set name = ?, sort = coalesce(?, sort), collapsed = coalesce(?, collapsed), updated_at = ? where id = ?",
		name, sort, collapsed, date.Now(ctx), id); err != nil {
		return Group{}, err
	}

	return FindGroup(ctx, id)
}

func SoftDeleteGroup(ctx context.Context, id int64) error {
	if _, err := FindGroup(ctx, id); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "update shortcut_groups set deleted_at = ? where id = ?", date.Now(ctx), id)

	return err
}

func RestoreGroup(ctx context.Context, id int64) (Group, error) {
	if _, err := db.Exec(ctx, "update shortcut_groups set deleted_at = null, updated_at = ? where id = ?", date.Now(ctx), id); err != nil {
		return Group{}, err
	}

	return FindGroup(ctx, id)
}
