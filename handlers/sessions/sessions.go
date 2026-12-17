package sessions

import (
	"errors"
	"log/slog"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/store"
	"app/terminals"
)

type StartSession struct {
	ShortcutID  *int64 `json:"shortcut_id"`
	WorkspaceID *int64 `json:"workspace_id"`
}

func (f *StartSession) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShortcutID, rule.Exists("shortcuts", "id").Where("deleted_at", nil)),
		rule.Field(&f.WorkspaceID, liveWorkspace()),
	)
}

type UpdateSession struct {
	Name        string                       `json:"name"`
	WorkspaceID validation.Sometimes[*int64] `json:"workspace_id"`
}

func (f *UpdateSession) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(80)),
		rule.Field(&f.WorkspaceID, liveWorkspace()),
	)
}

type CloseSessions struct {
	IDs []string `json:"ids"`
}

func (f *CloseSessions) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IDs, rule.Required, rule.Max(100), rule.Each(rule.Required, rule.UUID, rule.Distinct)))
}

type OrderSessions struct {
	IDs []string `json:"ids"`
}

func (f *OrderSessions) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IDs, rule.Required, rule.Max(100), rule.Each(rule.Required, rule.UUID, rule.Distinct)))
}

func liveWorkspace() validation.Rule {
	return rule.Exists("workspaces", "id").Where("deleted_at", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StartSession]()
	if err != nil {
		return web.Fail(err)
	}

	session, err := actions.StartSession(r, services.From(r).Terminals, form.ShortcutID, form.WorkspaceID)
	if errors.Is(err, terminals.ErrNoDir) {
		return web.Invalid("cwd", "Folder kerja sesi ini sudah tidak ada.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(session)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSession]()
	if err != nil {
		return web.Fail(err)
	}

	workspaceID, setWorkspace := form.WorkspaceID.Get()
	session, err := store.UpdateTerminalSession(r, r.PathValue("session"), form.Name, setWorkspace, workspaceID)
	if err != nil {
		return web.Fail(err)
	}
	session.Alive = services.From(r).Terminals.Live()[session.ID]

	return web.JSON(session)
}

func Restart(r *web.Request) *web.Response {
	session, err := actions.RestartSession(r, services.From(r).Terminals, r.PathValue("session"))
	if errors.Is(err, terminals.ErrNoDir) {
		return web.Invalid("cwd", "Folder kerja sesi ini sudah tidak ada.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(session)
}

func Restore(r *web.Request) *web.Response {
	restored, err := actions.RestoreSessions(r, services.From(r).Terminals)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(restored)
}

func Close(r *web.Request) *web.Response {
	form, err := r.Validate[CloseSessions]()
	if err != nil {
		return web.Fail(err)
	}

	closed, relaunch, err := actions.CloseSessions(r, services.From(r).Terminals, form.IDs)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"closed": closed, "relaunch": relaunch})
}

func Order(r *web.Request) *web.Response {
	form, err := r.Validate[OrderSessions]()
	if err != nil {
		return web.Fail(err)
	}
	if err := store.OrderTerminalSessions(r, form.IDs); err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "sessions: reordered", "count", len(form.IDs))

	return web.NoContent()
}
