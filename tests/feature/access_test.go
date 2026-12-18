package feature_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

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

	client.Get(tests.URL("/")).AssertStatus(http.StatusUnauthorized).AssertSee("Buka link masuk")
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

func TestAOneTimeLinkSignsInOneBrowserOnce(t *testing.T) {
	client := tests.New(t)
	stubSameUser(t, true)
	link, err := access.OneTimeURL(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.WithoutRedirects().Get(link).AssertStatus(http.StatusSeeOther).AssertRedirect("/")
	client.Get(tests.URL("/")).AssertOK()
	client.WithoutRedirects().Get(link).AssertStatus(http.StatusSeeOther).AssertRedirect("/")

	other := client.NewBrowser()
	other.Get(link).AssertStatus(http.StatusForbidden).AssertSee("Buka link masuk")
	other.Get(tests.URL("/")).AssertStatus(http.StatusUnauthorized)
}

func TestAnExpiredLinkIsRefused(t *testing.T) {
	client := tests.New(t)
	stubSameUser(t, true)
	link, err := access.OneTimeURL(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(2 * time.Minute).Get(link).AssertStatus(http.StatusForbidden)
	client.Get(tests.URL("/")).AssertStatus(http.StatusUnauthorized)
}

func TestALinkFromAnotherUsersProgramIsRefusedAndStaysUsable(t *testing.T) {
	client := tests.New(t)
	link, err := access.OneTimeURL(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	stubSameUser(t, false)
	client.Get(link).AssertStatus(http.StatusForbidden)
	client.Get(tests.URL("/")).AssertStatus(http.StatusUnauthorized)

	stubSameUser(t, true)
	client.WithoutRedirects().Get(link).AssertStatus(http.StatusSeeOther).AssertRedirect("/")
	client.Get(tests.URL("/")).AssertOK()
}

func TestTheLockedPageOpensALoginLinkInTheBrowser(t *testing.T) {
	client := tests.New(t)
	stubSameUser(t, true)
	var opened []string
	stubBrowser(t, func(url string) error {
		opened = append(opened, url)
		return nil
	})

	client.Post(tests.URL("/auth/open"), nil).AssertOK().AssertSee("Link masuk sudah dibuka")
	if len(opened) != 1 || !strings.HasPrefix(opened[0], tests.URL("/auth?t=")) {
		t.Fatalf("opened %q", opened)
	}

	browser := client.NewBrowser()
	browser.WithoutRedirects().Get(opened[0]).AssertStatus(http.StatusSeeOther).AssertRedirect("/")
	browser.Get(tests.URL("/")).AssertOK()
	client.Get(tests.URL("/")).AssertStatus(http.StatusUnauthorized)
}

func TestTheLockedPageOpensOneLinkAtATime(t *testing.T) {
	client := tests.New(t)
	stubSameUser(t, true)
	opened := 0
	stubBrowser(t, func(string) error {
		opened++
		return nil
	})

	client.Post(tests.URL("/auth/open"), nil).AssertOK()
	client.Post(tests.URL("/auth/open"), nil).AssertStatus(http.StatusTooManyRequests).AssertSee("Link masuk sudah dibuka")
	client.Travel(5*time.Second).Post(tests.URL("/auth/open"), nil).AssertOK()
	if opened != 2 {
		t.Fatalf("opened %d links, want 2", opened)
	}
}

func TestTheLockedPageSaysWhenNoBrowserOpens(t *testing.T) {
	client := tests.New(t)
	stubSameUser(t, true)
	stubBrowser(t, func(string) error { return errors.New("no desktop") })

	client.Post(tests.URL("/auth/open"), nil).AssertStatus(http.StatusServiceUnavailable).AssertSee("term-manager token")
}

func TestOtherSitesCannotOpenALoginLink(t *testing.T) {
	client := tests.New(t)
	stubSameUser(t, true)
	stubBrowser(t, func(string) error {
		t.Error("a cross-site request opened the browser")
		return nil
	})

	client.WithHeader("Sec-Fetch-Site", "cross-site").Post(tests.URL("/auth/open"), nil).AssertStatus(http.StatusForbidden)
	client.WithHeader("Sec-Fetch-Site", "").Post(tests.URL("/auth/open"), nil).AssertStatus(http.StatusForbidden)
}

func TestAnotherUsersProgramCannotOpenALoginLink(t *testing.T) {
	client := tests.New(t)
	stubSameUser(t, false)
	stubBrowser(t, func(string) error {
		t.Error("another user's program opened the browser")
		return nil
	})

	client.Post(tests.URL("/auth/open"), nil).AssertStatus(http.StatusForbidden).AssertSee("Buka link masuk")
}

func stubSameUser(t *testing.T, same bool) {
	previous := access.SameUser
	access.SameUser = func(string, string) (bool, error) { return same, nil }
	t.Cleanup(func() { access.SameUser = previous })
}

func stubBrowser(t *testing.T, open func(url string) error) {
	previous := access.OpenBrowser
	access.OpenBrowser = open
	t.Cleanup(func() { access.OpenBrowser = previous })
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
