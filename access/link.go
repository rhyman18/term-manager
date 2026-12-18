package access

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"golang.org/x/term"

	"app/store"
)

const (
	linkSetting  = "login_link"
	linkLifetime = 2 * time.Minute
	openCooldown = 5 * time.Second
)

// NOTE: the link travels on the launcher's command line, which other local
// users can read, so it is single-use, short-lived and accepted only from a
// program of this user (sameUser).
func OneTimeURL(ctx context.Context) (string, error) {
	code := base64.RawURLEncoding.EncodeToString(randomBytes(32))
	expires := date.Now(ctx).Add(linkLifetime).Unix()
	if err := store.PutSetting(ctx, linkSetting, code+" "+strconv.FormatInt(expires, 10)); err != nil {
		return "", err
	}

	return config.From(ctx).App.URL + "/auth?t=" + code, nil
}

func useLink(r *web.Request, given string) bool {
	value, err := store.Setting(r, linkSetting)
	if err != nil {
		if !db.IsNotFound(err) {
			slog.ErrorContext(r, "access: cannot read the login link", "error", err)
		}
		return false
	}

	code, expires, _ := strings.Cut(value, " ")
	until, err := strconv.ParseInt(expires, 10, 64)
	if err != nil || subtle.ConstantTimeCompare([]byte(given), []byte(code)) != 1 || date.Now(r).Unix() >= until {
		return false
	}
	if !fromThisUser(r) {
		return false
	}

	used, err := store.DeleteSetting(r, linkSetting, value)
	if err != nil {
		slog.ErrorContext(r, "access: cannot use the login link", "error", err)
	}

	return used
}

// NOTE: a variable so tests, whose requests come from no real socket, can
// stand in for the check.
var SameUser = sameUser

func fromThisUser(r *web.Request) bool {
	server := ""
	if local, ok := r.Request.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		server = local.String()
	}
	same, err := SameUser(r.RemoteAddr, server)
	if !same {
		slog.WarnContext(r, "access: refused a request from another user's program", "ip", r.IP(), "error", err)
	}

	return same
}

var openedOnStart sync.Once

// NOTE: a tick is the only hook that runs once the server listens; the Once
// keeps it to the first run.
var OpenTick = laravel.Tick{
	Name:        "open-browser",
	Every:       24 * time.Hour,
	Immediately: true,
	When:        func(host laravel.Host) bool { return host.IsServer() },
	Run: func(ctx context.Context) error {
		openedOnStart.Do(func() { OpenFromTerminal(ctx) })

		return nil
	},
}

// NOTE: services (launchd, systemd) and `npm run dev` have no terminal on
// stdout, so only a start from a terminal opens a browser.
func OpenFromTerminal(ctx context.Context) {
	if !FromTerminal() {
		return
	}

	url, err := OneTimeURL(ctx)
	if err == nil {
		err = OpenBrowser(url)
	}
	if err != nil {
		slog.WarnContext(ctx, "access: cannot open a browser; run `./term-manager token` and open the printed URL", "error", err)
		return
	}
	slog.InfoContext(ctx, "access: opened Term Manager in the browser", "url", config.From(ctx).App.URL)
}

func FromTerminal() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}

func openedRecently(r *web.Request) bool {
	value, err := store.Setting(r, linkSetting)
	if err != nil {
		return false
	}
	_, expires, _ := strings.Cut(value, " ")
	until, err := strconv.ParseInt(expires, 10, 64)

	return err == nil && date.Now(r).Unix() < until-int64((linkLifetime-openCooldown)/time.Second)
}
