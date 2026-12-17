package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/access"
	"app/backup"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/resources"
	"app/routes"
	"app/services"
	"app/terminals"
)

func Options(sessions *terminals.Manager) laravel.Options {
	return laravel.Options{
		Configure: configure,
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Prepend(access.HostAllowlist{})
			m.Replace(middleware.ValidateCSRFToken{OriginOnly: true})
			m.Global.Append(access.SecurityHeaders{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Ticks: []laravel.Tick{backup.Tick},

		Services: laravel.BuildServices(func(env *config.Env, app *laravel.App) services.Services {
			return services.New(env, app, sessions)
		}),
	}
}

func configure(cfg *config.Config, env *config.Env) {
	cfg.Database.URL = databaseURL(cfg.Database.URL)
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
