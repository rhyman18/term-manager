package access

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strconv"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

const grantedKey = "access.granted"

// NOTE: an exact Host check stops DNS rebinding, where another domain resolves to 127.0.0.1.
type HostAllowlist struct{}

func (HostAllowlist) Handle(r *web.Request, next web.Next) *web.Response {
	if !allowedHost(r, r.Host) {
		slog.WarnContext(r, "access: host refused", "host", r.Host)
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

// NOTE: browsers apply neither CORS nor CSRF checks to WebSocket handshakes, so the socket checks Origin itself.
func AllowedOrigin(r *web.Request, origin string) bool {
	host, ok := cutScheme(origin)

	return ok && allowedHost(r, host)
}

type Required struct{}

func Granted(r *web.Request) bool {
	granted, _ := r.Session().Get(grantedKey).(bool)

	return granted
}

func (Required) Handle(r *web.Request, next web.Next) *web.Response {
	if Granted(r) {
		return next(r)
	}

	if r.ExpectsJSON() || r.Header.Get("Upgrade") != "" {
		return web.JSON(map[string]string{"message": "Belum masuk. Jalankan `term-manager token` lalu buka URL-nya."}).WithStatus(http.StatusUnauthorized)
	}

	return web.HTML(lockedPage).WithStatus(http.StatusUnauthorized)
}

func Login(r *web.Request) *web.Response {
	token, err := Token(r)
	if err != nil {
		return web.Fail(err)
	}

	given := r.URL.Query().Get("t")
	if given == "" || subtle.ConstantTimeCompare([]byte(given), []byte(token)) != 1 {
		slog.WarnContext(r, "access: login refused", "ip", r.IP())
		return web.Abort(http.StatusForbidden)
	}

	r.Session().Regenerate()
	r.Session().Put(grantedKey, true)
	slog.InfoContext(r, "access: login granted", "ip", r.IP())

	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}

func allowedHost(r *web.Request, host string) bool {
	port := strconv.Itoa(config.From(r).Server.Port)

	return host == "127.0.0.1:"+port || host == "localhost:"+port
}

func cutScheme(origin string) (string, bool) {
	const scheme = "http://"
	if len(origin) <= len(scheme) || origin[:len(scheme)] != scheme {
		return "", false
	}

	return origin[len(scheme):], true
}

const lockedPage = `<!DOCTYPE html>
<html lang="id">
<head><meta charset="utf-8"><title>Term Manager terkunci</title></head>
<body style="margin:0;min-height:100vh;display:grid;place-items:center;background:#12151c;color:#e0e0e0;font:14px/1.5 system-ui,sans-serif">
<main style="max-width:32rem;padding:24px">
<h1 style="font-size:16px;font-weight:600;margin:0 0 8px">Term Manager terkunci</h1>
<p style="margin:0;color:#8f98a3">Jalankan <code style="color:#e0e0e0">./term-manager token</code> di folder aplikasi, lalu buka URL yang dicetak di browser ini.</p>
</main>
</body>
</html>`
