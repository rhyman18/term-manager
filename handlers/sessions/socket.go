package sessions

import (
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/access"
	"app/services"
)

func Socket(r *web.Request) *web.Response {
	if !access.AllowedOrigin(r, r.Header.Get("Origin")) {
		slog.WarnContext(r, "sessions: WebSocket origin refused", "origin", r.Header.Get("Origin"))
		return web.Abort(http.StatusForbidden)
	}

	session, ok := services.From(r).Terminals.Get(r.PathValue("session"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return web.WrapHandler(http.HandlerFunc(session.Serve))(r)
}
