package pages

import (
	"context"
	"slices"
	"strconv"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/handlers/fonts"
	"app/services"
	"app/store"
)

type DashboardQuery struct {
	WS string `json:"ws"`
}

type ManageQuery struct {
	Tab string `json:"tab"`
}

type Trash struct {
	Shortcuts  []store.Shortcut  `json:"shortcuts"`
	Groups     []store.Group     `json:"groups"`
	Workspaces []store.Workspace `json:"workspaces"`
}

var manageTabs = []string{"shortcuts", "workspaces", "trash", "settings"}

// NOTE: the 404 fallback renders through Inertia without access.Required, so
// nothing about sessions or shortcuts is shared until the visitor logged in.
func Share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{"name": config.From(r).App.Name}
	if !access.Granted(r) {
		return props, nil
	}

	terminals := services.From(r).Terminals
	props["host"] = r.Host
	props["sf_mono"] = fonts.HasSFMono()
	props["sessions"] = inertia.Lazy(func(ctx context.Context) ([]store.TerminalSession, error) {
		return actions.ListSessions(ctx, terminals)
	})
	props["workspaces"] = inertia.Lazy(store.Workspaces)
	props["shortcuts"] = inertia.Lazy(store.Shortcuts)
	props["settings"] = inertia.Lazy(store.UISettings)

	return props, nil
}

func Dashboard(r *web.Request) *web.Response {
	query, err := r.Query[DashboardQuery]()
	if err != nil {
		return web.Fail(err)
	}
	settings, err := store.UISettings(r)
	if err != nil {
		return web.Fail(err)
	}

	view := "all"
	for _, candidate := range []string{query.WS, settings.WallView} {
		if wallView(r, candidate) {
			view = candidate
			break
		}
	}

	return inertia.Render("Dashboard", inertia.Props{"view": view})
}

func Manage(r *web.Request) *web.Response {
	query, err := r.Query[ManageQuery]()
	if err != nil {
		return web.Fail(err)
	}

	tab := query.Tab
	if !slices.Contains(manageTabs, tab) {
		tab = manageTabs[0]
	}

	return inertia.Render("Manage", inertia.Props{
		"tab":    tab,
		"groups": inertia.Lazy(store.Groups),
		"trash":  inertia.Lazy(trash),
	})
}

func wallView(ctx context.Context, view string) bool {
	if view == "all" || view == "none" {
		return true
	}
	id, err := strconv.ParseInt(view, 10, 64)
	if err != nil || id < 1 {
		return false
	}
	_, err = store.FindWorkspace(ctx, id)

	return err == nil
}

func trash(ctx context.Context) (Trash, error) {
	shortcuts, err := store.DeletedShortcuts(ctx)
	if err != nil {
		return Trash{}, err
	}
	groups, err := store.DeletedGroups(ctx)
	if err != nil {
		return Trash{}, err
	}
	workspaces, err := store.DeletedWorkspaces(ctx)
	if err != nil {
		return Trash{}, err
	}

	return Trash{Shortcuts: shortcuts, Groups: groups, Workspaces: workspaces}, nil
}
