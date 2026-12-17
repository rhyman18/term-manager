package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/terminals"
)

type Services struct {
	Terminals *terminals.Manager
}

func New(env *config.Env, app *laravel.App, sessions *terminals.Manager) Services {
	return Services{Terminals: sessions}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
