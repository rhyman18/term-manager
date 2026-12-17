package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"app/access"
	"app/tests"
)

func TestForeignHostsAreRefused(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertStatus(http.StatusForbidden)
	client.Get("http://127.0.0.1:9999/").AssertStatus(http.StatusForbidden)
	client.Get("http://evil.test:7790/").AssertStatus(http.StatusForbidden)
}

func TestPagesNeedTheLoginToken(t *testing.T) {
	client := tests.New(t)

	client.Get(tests.URL("/")).AssertStatus(http.StatusUnauthorized).AssertSee("term-manager token")
	client.GetJSON(tests.URL("/")).AssertStatus(http.StatusUnauthorized)
	client.Get("http://localhost:7790/").AssertStatus(http.StatusUnauthorized)
}

func TestAWrongTokenIsRefused(t *testing.T) {
	client := tests.New(t)

	client.Get(tests.URL("/auth")).AssertStatus(http.StatusForbidden)
	client.Get(tests.URL("/auth?t=nope")).AssertStatus(http.StatusForbidden)
	client.Get(tests.URL("/")).AssertStatus(http.StatusUnauthorized)
}

func TestTheLoginURLSignsTheBrowserIn(t *testing.T) {
	client := tests.New(t)
	login, err := access.LoginURL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(login, tests.URL("/auth?t=")) {
		t.Fatalf("login URL %q does not point at this server", login)
	}

	client.WithoutRedirects().Get(login).AssertStatus(http.StatusSeeOther).AssertRedirect("/")
	client.Get(tests.URL("/")).AssertOK()
}

func TestTheTokenStaysTheSame(t *testing.T) {
	client := tests.New(t)

	first, err := access.Token(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	second, err := access.Token(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if first != second || len(first) < 40 {
		t.Fatalf("token changed or is short: %d chars", len(first))
	}
}

func TestResponsesCarryTheSecurityHeaders(t *testing.T) {
	client := tests.New(t)

	res := client.Get(tests.URL("/"))
	csp := res.Header.Get("Content-Security-Policy")
	for _, want := range []string{"script-src 'nonce-", "frame-ancestors 'none'", "connect-src 'self' ws://127.0.0.1:7790"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP %q lacks %q", csp, want)
		}
	}
	if got := res.Header.Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("Referrer-Policy = %q", got)
	}
}
