package shortcuts

import (
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/store"
)

type PatchShortcut struct {
	Favorite *bool                        `json:"favorite"`
	Sort     *int64                       `json:"sort"`
	GroupID  validation.Sometimes[*int64] `json:"group_id"`
}

func (f *PatchShortcut) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Sort, rule.Min(0)),
		rule.Field(&f.GroupID, liveGroup()),
	)
}

type BulkShortcuts struct {
	IDs     []int64 `json:"ids"`
	Action  string  `json:"action"`
	GroupID *int64  `json:"group_id"`
}

func (f *BulkShortcuts) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDs, rule.Required, rule.Max(500), rule.Each(rule.Min(1), rule.Distinct)),
		rule.Field(&f.Action, rule.Required, rule.In("favorite", "unfavorite", "move", "delete")),
		rule.Field(&f.GroupID, liveGroup()),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ShortcutInput]()
	if err != nil {
		return web.Fail(err)
	}

	shortcut, err := store.CreateShortcut(r, form.fields())
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "shortcuts: created", "shortcut", shortcut.ID)

	return web.Created(shortcut)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("shortcut")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ShortcutInput]()
	if err != nil {
		return web.Fail(err)
	}

	shortcut, err := store.UpdateShortcut(r, id, form.fields())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(shortcut)
}

func Patch(r *web.Request) *web.Response {
	id, err := r.PathInt("shortcut")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PatchShortcut]()
	if err != nil {
		return web.Fail(err)
	}

	groupID, setGroup := form.GroupID.Get()
	shortcut, err := store.PatchShortcut(r, id, store.ShortcutPatch{Favorite: form.Favorite, Sort: form.Sort, SetGroup: setGroup, GroupID: groupID})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(shortcut)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("shortcut")
	if err != nil {
		return web.Fail(err)
	}

	deleted, err := store.SoftDeleteShortcuts(r, []int64{id})
	if err != nil {
		return web.Fail(err)
	}
	if deleted == 0 {
		return web.Fail(&db.NotFoundError{})
	}
	slog.InfoContext(r, "shortcuts: moved to trash", "shortcut", id)

	return web.NoContent()
}

func Restore(r *web.Request) *web.Response {
	id, err := r.PathInt("shortcut")
	if err != nil {
		return web.Fail(err)
	}

	shortcut, err := store.RestoreShortcut(r, id)
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "shortcuts: restored", "shortcut", id)

	return web.JSON(shortcut)
}

func Bulk(r *web.Request) *web.Response {
	form, err := r.Validate[BulkShortcuts]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.BulkShortcuts(r, form.Action, form.IDs, form.GroupID); err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "shortcuts: bulk change", "action", form.Action, "count", len(form.IDs))

	return web.NoContent()
}
