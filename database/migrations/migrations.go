package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_settings_table", Run: createSettingsTable},
	{Name: "0001_01_01_000004_create_shortcuts_tables", Run: createShortcutsTables},
	{Name: "0001_01_01_000005_create_workspaces_tables", Run: createWorkspacesTables},
}
