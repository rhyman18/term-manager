package access

import (
	"crypto/rand"
	"strconv"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// NOTE: no-referrer keeps the login token in /auth?t= out of Referer headers.
type SecurityHeaders struct{}

func (SecurityHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	nonce := rand.Text()
	res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce)))

	port := strconv.Itoa(config.From(r).Server.Port)
	connect := []string{"'self'", "ws://127.0.0.1:" + port, "ws://localhost:" + port}
	style := []string{"'self'", "'unsafe-inline'"}
	if dev, hot := vite.From(r).HotURL(); hot {
		connect = append(connect, dev, "ws"+strings.TrimPrefix(dev, "http"))
		style = append(style, dev)
	}

	res.Header.Set("Content-Security-Policy", strings.Join([]string{
		"default-src 'self'",
		"script-src 'nonce-" + nonce + "' 'strict-dynamic'",
		"style-src " + strings.Join(style, " "),
		"connect-src " + strings.Join(connect, " "),
		"img-src 'self' data:",
		"font-src 'self'",
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}, "; "))
	res.Header.Set("Referrer-Policy", "no-referrer")

	return res
}
