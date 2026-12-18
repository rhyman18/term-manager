package bootstrap

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var generatedKey = regexp.MustCompile(`(?m)^APP_KEY=base64:[A-Za-z0-9+/]{43}=$`)

func TestEnsureEnvCreatesAPrivateEnvWithAKey(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureEnv(dir, []byte("APP_NAME=\"Term Manager\"\nAPP_KEY=\nSERVER_PORT=7790\n")); err != nil {
		t.Fatal(err)
	}

	content := readEnv(t, dir)
	if !generatedKey.MatchString(content) || !strings.Contains(content, "SERVER_PORT=7790\n") {
		t.Fatalf(".env lacks the defaults or a key:\n%s", strings.ReplaceAll(content, "APP_KEY=base64:", "APP_KEY=<key>"))
	}
	info, err := os.Stat(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf(".env has mode %o, want 600", got)
	}

	if err := EnsureEnv(dir, []byte("APP_KEY=\n")); err != nil {
		t.Fatal(err)
	}
	if again := readEnv(t, dir); again != content {
		t.Error("a second start changed .env")
	}
}

func TestEnsureEnvKeepsAnEnvThatHasAKey(t *testing.T) {
	dir := t.TempDir()
	own := "SERVER_PORT=7800\nAPP_KEY=base64:mine\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(own), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := EnsureEnv(dir, []byte("APP_KEY=\n")); err != nil {
		t.Fatal(err)
	}
	if got := readEnv(t, dir); got != own {
		t.Errorf(".env changed to %q", got)
	}
}

func TestEnsureEnvAddsAKeyToAnEnvWithoutOne(t *testing.T) {
	for name, own := range map[string]string{
		"empty line": "SERVER_PORT=7800\nAPP_KEY=\nAPP_DEBUG=false",
		"quoted":     "SERVER_PORT=7800\nAPP_KEY=\"\"\nAPP_DEBUG=false",
		"no line":    "SERVER_PORT=7800\nAPP_DEBUG=false",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(own), 0o644); err != nil {
				t.Fatal(err)
			}

			if err := EnsureEnv(dir, nil); err != nil {
				t.Fatal(err)
			}
			got := readEnv(t, dir)
			if !generatedKey.MatchString(got) || !strings.Contains(got, "SERVER_PORT=7800\n") || !strings.Contains(got, "APP_DEBUG=false") {
				t.Errorf(".env lost a line or has no key: %q", generatedKey.ReplaceAllString(got, "APP_KEY=<key>"))
			}
			if strings.Count(got, "APP_KEY=") != 1 {
				t.Errorf(".env has %d APP_KEY lines", strings.Count(got, "APP_KEY="))
			}
		})
	}
}

func readEnv(t *testing.T, dir string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}
