package bootstrap

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/access"
)

// NOTE: with start at login on, the server already listens; running
// ./term-manager then only opens the browser instead of failing on a busy port.
func AlreadyRunning(options laravel.Options) (bool, error) {
	app, err := laravel.New(options)
	if err != nil {
		return false, err
	}
	defer app.Close()

	ctx := app.Context(context.Background())
	cfg := config.From(ctx)
	addr := net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port))
	client := http.Client{Timeout: time.Second}
	res, err := client.Get("http://" + addr + "/up")
	if err != nil {
		return false, nil
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false, nil
	}
	if own, err := access.OwnListener(addr); err != nil || !own {
		return false, fmt.Errorf("%s answers, but not as a program of this user; stop that program or set SERVER_PORT in .env (%v)", addr, err)
	}

	fmt.Println("Term Manager is already running at " + cfg.App.URL + ".")
	access.OpenFromTerminal(ctx)

	return true, nil
}
