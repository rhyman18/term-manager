package workspaces

import (
	"log/slog"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/store"
)

type WorkspaceInput struct {
	Name        string  `json:"name"`
	Sort        *int64  `json:"sort"`
	ShortcutIDs []int64 `json:"shortcut_ids"`
}

func (f *WorkspaceInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Sort, rule.Min(0)),
		rule.Field(&f.ShortcutIDs, rule.Max(100), rule.Each(rule.Distinct, rule.Exists("shortcuts", "id").Where("deleted_at", nil))),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[WorkspaceInput]()
	if err != nil {
		return web.Fail(err)
	}

	workspace, err := store.CreateWorkspace(r, form.Name, form.ShortcutIDs)
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "workspaces: created", "workspace", workspace.ID, "shortcuts", len(workspace.ShortcutIDs))

	return web.Created(workspace)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("workspace")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[WorkspaceInput]()
	if err != nil {
		return web.Fail(err)
	}

	workspace, err := store.UpdateWorkspace(r, id, form.Name, form.Sort, form.ShortcutIDs)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(workspace)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("workspace")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteWorkspace(r, id); err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "workspaces: moved to trash", "workspace", id)

	return web.NoContent()
}

func Restore(r *web.Request) *web.Response {
	id, err := r.PathInt("workspace")
	if err != nil {
		return web.Fail(err)
	}

	workspace, err := store.RestoreWorkspace(r, id)
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "workspaces: restored", "workspace", id)

	return web.JSON(workspace)
}

func Open(r *web.Request) *web.Response {
	id, err := r.PathInt("workspace")
	if err != nil {
		return web.Fail(err)
	}

	started, err := actions.OpenWorkspace(r, services.From(r).Terminals, id)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(started)
}
