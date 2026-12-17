package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
}
