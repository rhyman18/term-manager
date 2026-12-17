package shortcuts

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/store"
)

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type ShortcutInput struct {
	GroupID  *int64            `json:"group_id"`
	Name     string            `json:"name"`
	Command  string            `json:"command"`
	Cwd      string            `json:"cwd"`
	Env      map[string]string `json:"env"`
	Keywords string            `json:"keywords"`
	Favorite bool              `json:"favorite"`
}

func (f *ShortcutInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GroupID, liveGroup()),
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Command, rule.Max(4096)),
		rule.Field(&f.Cwd, rule.Max(1024), rule.Func(directory)),
		rule.Field(&f.Env, rule.Max(50), rule.Func(envVars)),
		rule.Field(&f.Keywords, rule.Max(512)),
	)
}

func (f *ShortcutInput) fields() store.ShortcutFields {
	return store.ShortcutFields{
		GroupID:  f.GroupID,
		Name:     f.Name,
		Command:  f.Command,
		Cwd:      expandHome(f.Cwd),
		Env:      f.Env,
		Keywords: f.Keywords,
		Favorite: f.Favorite,
	}
}

func liveGroup() validation.Rule {
	return rule.Exists("shortcut_groups", "id").Where("deleted_at", nil)
}

func directory(ctx context.Context, field validation.Field) error {
	info, err := os.Stat(expandHome(field.String()))
	if err != nil || !info.IsDir() {
		return field.Fail("The :attribute must be an existing directory.")
	}

	return nil
}

func envVars(ctx context.Context, field validation.Field) error {
	env, _ := field.Value.(map[string]string)
	for name, value := range env {
		if !envName.MatchString(name) {
			return field.Fail("The :attribute names must be letters, digits and underscores.")
		}
		if len(value) > 4096 {
			return field.Fail("Each :attribute value may be at most 4096 bytes.")
		}
	}

	return nil
}

func expandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}

	return filepath.Join(home, strings.TrimPrefix(path, "~"))
}
