package tests

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"app/access"
	"app/bootstrap"
	"app/terminals"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{laraveltest.Env(env(nil)), laraveltest.RefreshDatabase}, with...)

	return laraveltest.New(t, options(t), with...)
}

// NOTE: SQLite cannot VACUUM inside the transaction RefreshDatabase wraps
// each test in, so backup tests use a migrated file of their own instead.
func WithDatabaseFile(t testing.TB, path string) *laraveltest.Client {
	client := laraveltest.New(t, options(t), laraveltest.Env(env(map[string]string{"DATABASE_URL": "sqlite://" + path})))
	client.Command("migrate").AssertSuccessful()

	return client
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

func options(t testing.TB) laravel.Options {
	base := append(os.Environ(), "HOME="+t.TempDir(), "SHELL=/bin/sh")
	sessions := terminals.NewManager(base, filepath.Join(t.TempDir(), "shell"))
	t.Cleanup(sessions.Shutdown)

	return bootstrap.Options(sessions)
}

func env(extra map[string]string) map[string]string {
	env := map[string]string{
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
	}
	maps.Copy(env, extra)

	return env
}
