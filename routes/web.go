package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/sessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/auth", access.Login)

	route.Middleware(access.Required{}).Group(func(route *routing.Router) {
		route.Get("/", welcome.Show)
		route.Get("/ws/sessions/{session}", sessions.Socket).Timeout(0)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
