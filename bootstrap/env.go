package bootstrap

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.laravel.com/crypt"
)

var appKeyLine = regexp.MustCompile(`(?m)^[ \t]*(?:export[ \t]+)?APP_KEY[ \t]*=(.*)$`)

func EnsureEnv(dir string, example []byte) error {
	path := filepath.Join(dir, ".env")
	content, err := os.ReadFile(path)
	exists := err == nil
	switch {
	case errors.Is(err, fs.ErrNotExist):
		content = example
	case err != nil:
		return fmt.Errorf("cannot read %s: %w", path, err)
	}

	if exists && hasKey(content) {
		return nil
	}
	if !hasKey(content) {
		content = withKey(content, crypt.GenerateKey(crypt.AES256CBC))
	}

	return write(path, content, exists)
}

func hasKey(content []byte) bool {
	match := appKeyLine.FindSubmatch(content)
	if match == nil {
		return false
	}
	value := strings.Trim(strings.TrimSpace(string(match[1])), `"'`)

	return value != "" && value != "null" && value != "(null)" && value != "empty" && value != "(empty)"
}

func withKey(content []byte, key string) []byte {
	if appKeyLine.Match(content) {
		return appKeyLine.ReplaceAllLiteral(content, []byte("APP_KEY="+key))
	}
	if len(content) > 0 && content[len(content)-1] != '\n' {
		content = append(content, '\n')
	}

	return append(content, "APP_KEY="+key+"\n"...)
}

// NOTE: the server and `./term-manager token` (or the start-at-login service)
// can start together on a first run; linking a finished temp file makes one of
// them win, so both load the same key. Filesystems without hard links get an
// exclusive create instead.
func write(path string, content []byte, replace bool) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".env.*")
	if err != nil {
		return fmt.Errorf("cannot write %s: %w", path, err)
	}
	defer os.Remove(tmp.Name())

	_, err = tmp.Write(content)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), 0o600)
	}
	if err == nil && replace {
		err = os.Rename(tmp.Name(), path)
	}
	if err == nil && !replace {
		if err = os.Link(tmp.Name(), path); err != nil && !errors.Is(err, fs.ErrExist) {
			err = create(path, content)
		}
		if errors.Is(err, fs.ErrExist) {
			err = nil
		}
	}
	if err != nil {
		return fmt.Errorf("cannot write %s: %w", path, err)
	}

	return nil
}

func create(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}

	return err
}
