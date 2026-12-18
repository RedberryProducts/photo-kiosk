package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/cloud"
)

type Services struct {
	Cloud *cloud.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Cloud: cloud.NewClient(env.String("SERVER_URL", ""), env.String("KIOSK_TOKEN", ""), int64(env.Int("KIOSK_EVENT_ID", 0))),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
