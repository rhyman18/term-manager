package groups

import (
	"log/slog"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/store"
)

type StoreGroup struct {
	Name string `json:"name"`
}

func (f *StoreGroup) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(60)))
}

type UpdateGroup struct {
	Name      string `json:"name"`
	Sort      *int64 `json:"sort"`
	Collapsed *bool  `json:"collapsed"`
}

func (f *UpdateGroup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Sort, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreGroup]()
	if err != nil {
		return web.Fail(err)
	}

	group, err := store.CreateGroup(r, form.Name)
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "groups: created", "group", group.ID)

	return web.Created(group)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateGroup]()
	if err != nil {
		return web.Fail(err)
	}

	group, err := store.UpdateGroup(r, id, form.Name, form.Sort, form.Collapsed)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(group)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteGroup(r, id); err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "groups: moved to trash", "group", id)

	return web.NoContent()
}

func Restore(r *web.Request) *web.Response {
	id, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}

	group, err := store.RestoreGroup(r, id)
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "groups: restored", "group", id)

	return web.JSON(group)
}
