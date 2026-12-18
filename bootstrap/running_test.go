package bootstrap

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	laravel "go.laravel.com"
)

func TestAlreadyRunningFindsAServerOnThePort(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/up" {
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	if running, err := AlreadyRunning(onPort(t, server.Listener.Addr())); err != nil || !running {
		t.Fatalf("running = %v, err = %v", running, err)
	}

	server.Close()
	if running, err := AlreadyRunning(onPort(t, server.Listener.Addr())); err != nil || running {
		t.Fatalf("after close: running = %v, err = %v", running, err)
	}
}

func onPort(t *testing.T, addr net.Addr) laravel.Options {
	t.Helper()
	options := fileOptions(t, t.TempDir())
	options.Env = options.Env.With(map[string]string{
		"SERVER_HOST": "127.0.0.1",
		"SERVER_PORT": strconv.Itoa(addr.(*net.TCPAddr).Port),
	})

	return options
}
