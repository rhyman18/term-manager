package tests

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"app/access"
	"app/bootstrap"
	"app/terminals"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_URL":              "http://127.0.0.1:7790",
			"DATABASE_URL":         "sqlite::memory:",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SERVER_PORT":          "7790",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	base := append(os.Environ(), "HOME="+t.TempDir(), "SHELL=/bin/sh")
	sessions := terminals.NewManager(base, filepath.Join(t.TempDir(), "shell"))
	t.Cleanup(sessions.Shutdown)

	return laraveltest.New(t, bootstrap.Options(sessions), with...)
}

func URL(path string) string {
	return "http://127.0.0.1:7790" + path
}

func SignedIn(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	client := New(t, with...)
	login, err := access.LoginURL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Get(login).AssertOK()

	return client
}
