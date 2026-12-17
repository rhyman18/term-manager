package feature_test

import (
	"net/http"
	"testing"

	"app/tests"
)

func TestTheSocketNeedsALogin(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Origin", tests.URL("")).WithHeader("Upgrade", "websocket").
		Get(tests.URL("/ws/sessions/x")).AssertStatus(http.StatusUnauthorized)
}

func TestTheSocketRefusesForeignOrigins(t *testing.T) {
	client := tests.SignedIn(t)

	for _, origin := range []string{"", "http://evil.test:7790", "http://127.0.0.1:5173", "https://127.0.0.1:7790"} {
		client.WithHeader("Origin", origin).Get(tests.URL("/ws/sessions/x")).AssertStatus(http.StatusForbidden)
	}
}

func TestTheSocketNeedsARunningSession(t *testing.T) {
	client := tests.SignedIn(t)

	client.WithHeader("Origin", tests.URL("")).Get(tests.URL("/ws/sessions/missing")).AssertStatus(http.StatusNotFound)
}
