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
		return web.JSON(map[string]string{"message": "Belum masuk. Muat ulang halaman lalu pilih Buka link masuk."}).WithStatus(http.StatusUnauthorized)
	}

	return web.HTML(lockedPage).WithStatus(http.StatusUnauthorized)
}

func Login(r *web.Request) *web.Response {
	token, err := Token(r)
	if err != nil {
		return web.Fail(err)
	}

	given := r.URL.Query().Get("t")
	if given == "" || (subtle.ConstantTimeCompare([]byte(given), []byte(token)) != 1 && !useLink(r, given)) {
		if Granted(r) {
			return web.Redirect("/").WithStatus(http.StatusSeeOther)
		}
		slog.WarnContext(r, "access: login refused", "ip", r.IP())
		return web.HTML(lockedPage).WithStatus(http.StatusForbidden)
	}

	r.Session().Regenerate()
	r.Session().Put(grantedKey, true)
	slog.InfoContext(r, "access: login granted", "ip", r.IP())

	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}

func Open(r *web.Request) *web.Response {
	if !fromThisUser(r) {
		return web.HTML(lockedPage).WithStatus(http.StatusForbidden)
	}
	if openedRecently(r) {
		return web.HTML(openedPage).WithStatus(http.StatusTooManyRequests)
	}
	url, err := OneTimeURL(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := OpenBrowser(url); err != nil {
		slog.WarnContext(r, "access: cannot open a browser", "error", err)
		return web.HTML(notOpenedPage).WithStatus(http.StatusServiceUnavailable)
	}
	slog.InfoContext(r, "access: login link opened in the default browser", "ip", r.IP())

	return web.HTML(openedPage)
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

var (
	lockedPage = page("Term Manager terkunci", `<p style="margin:0 0 16px;color:#8f98a3">Browser ini belum masuk. Term Manager bisa membuka link masuk sekali pakai di browser utama komputer ini.</p>
<form method="post" action="/auth/open" style="margin:0"><button type="submit" style="font:inherit;font-weight:600;color:#06080b;background:#67b5ed;border:0;border-radius:6px;padding:8px 14px;cursor:pointer">Buka link masuk</button></form>`)
	openedPage    = page("Link masuk sudah dibuka", `<p style="margin:0;color:#8f98a3">Lanjutkan di tab baru di browser utama. Link berlaku 2 menit dan hanya sekali pakai. Tab ini boleh ditutup.</p>`)
	notOpenedPage = page("Browser tidak bisa dibuka", `<p style="margin:0;color:#8f98a3">Term Manager tidak bisa membuka browser dari komputer ini. Jalankan <code style="color:#e0e0e0">./term-manager token</code> di folder aplikasi, lalu buka URL yang dicetak di browser ini.</p>`)
)

func page(title, body string) string {
	return `<!DOCTYPE html>
<html lang="id">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>` + title + `</title></head>
<body style="margin:0;min-height:100vh;display:grid;place-items:center;background:#12151c;color:#e0e0e0;font:14px/1.5 system-ui,sans-serif">
<main style="max-width:32rem;padding:24px">
<h1 style="font-size:16px;font-weight:600;margin:0 0 8px">` + title + `</h1>
` + body + `
</main>
</body>
</html>`
}
