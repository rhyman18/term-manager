package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/fonts"
	"app/handlers/groups"
	"app/handlers/pages"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/shortcuts"
	"app/handlers/workspaces"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/auth", access.Login)
	route.Post("/auth/open", access.Open)

	route.Middleware(access.Required{}).Group(func(route *routing.Router) {
		route.Get("/", pages.Dashboard)
		route.Get("/manage", pages.Manage)
		route.Put("/settings", settings.Update)
		route.Get("/fonts/sf-mono-terminal.ttf", fonts.SFMono)
		route.Get("/ws/sessions/{session}", sessions.Socket).Timeout(0)
		route.Post("/sessions", sessions.Store)
		route.Post("/sessions/restore", sessions.Restore)
		route.Post("/sessions/close", sessions.Close)
		route.Put("/sessions/order", sessions.Order)
		route.Patch("/sessions/{session}", sessions.Update)
		route.Post("/sessions/{session}/restart", sessions.Restart)

		route.Post("/groups", groups.Store)
		route.Put("/groups/{group}", groups.Update)
		route.Delete("/groups/{group}", groups.Destroy)
		route.Post("/groups/{group}/restore", groups.Restore)

		route.Post("/shortcuts", shortcuts.Store)
		route.Post("/shortcuts/bulk", shortcuts.Bulk)
		route.Put("/shortcuts/{shortcut}", shortcuts.Update)
		route.Patch("/shortcuts/{shortcut}", shortcuts.Patch)
		route.Delete("/shortcuts/{shortcut}", shortcuts.Destroy)
		route.Post("/shortcuts/{shortcut}/restore", shortcuts.Restore)

		route.Post("/workspaces", workspaces.Store)
		route.Put("/workspaces/{workspace}", workspaces.Update)
		route.Delete("/workspaces/{workspace}", workspaces.Destroy)
		route.Post("/workspaces/{workspace}/restore", workspaces.Restore)
		route.Post("/workspaces/{workspace}/open", workspaces.Open)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
