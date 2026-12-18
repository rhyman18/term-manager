package store

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"go.laravel.com/db"
)

func EnsureSetting(ctx context.Context, key, value string) (string, error) {
	if _, err := db.Exec(ctx, "insert into settings (key, value) values (?, ?) on conflict (key) do nothing", key, value); err != nil {
		return "", err
	}

	return db.SelectOne[string](ctx, "select value from settings where key = ?", key)
}

func Setting(ctx context.Context, key string) (string, error) {
	return db.SelectOne[string](ctx, "select value from settings where key = ?", key)
}

func PutSetting(ctx context.Context, key, value string) error {
	_, err := db.Exec(ctx, "insert into settings (key, value) values (?, ?) on conflict (key) do update set value = excluded.value", key, value)

	return err
}

// NOTE: deleting by key and value lets only one of two concurrent readers
// of the same value win.
func DeleteSetting(ctx context.Context, key, value string) (bool, error) {
	res, err := db.Exec(ctx, "delete from settings where key = ? and value = ?", key, value)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()

	return n == 1, err
}

type Settings struct {
	WallView          string `json:"wall_view"`
	SidebarWorkspaces int    `json:"sidebar_workspaces"`
	SidebarShortcuts  int    `json:"sidebar_shortcuts"`
	AlertKeywords     string `json:"alert_keywords"`
	Notifications     bool   `json:"notifications"`
}

type setting struct {
	Key   string
	Value string
}

// NOTE: the settings table also holds the login token and the one-time login
// link, so the UI only ever reads these keys.
var uiKeys = []string{"wall_view", "sidebar_workspaces", "sidebar_shortcuts", "alert_keywords", "notifications"}

func UISettings(ctx context.Context) (Settings, error) {
	rows, err := db.Select[setting](ctx, "select key, value from settings where key in (?)", db.In(uiKeys))
	if err != nil {
		return Settings{}, err
	}

	s := Settings{WallView: "all", SidebarWorkspaces: 5, SidebarShortcuts: 10}
	for _, row := range rows {
		switch row.Key {
		case "wall_view":
			s.WallView = row.Value
		case "sidebar_workspaces":
			s.SidebarWorkspaces, _ = strconv.Atoi(row.Value)
		case "sidebar_shortcuts":
			s.SidebarShortcuts, _ = strconv.Atoi(row.Value)
		case "alert_keywords":
			s.AlertKeywords = row.Value
		case "notifications":
			s.Notifications = row.Value == "1"
		}
	}

	return s, nil
}

func PutSettings(ctx context.Context, values map[string]string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for key, value := range values {
			if !slices.Contains(uiKeys, key) {
				return fmt.Errorf("store: unknown setting %q", key)
			}
			if _, err := db.Exec(ctx, "insert into settings (key, value) values (?, ?) on conflict (key) do update set value = excluded.value", key, value); err != nil {
				return err
			}
		}

		return nil
	})
}
