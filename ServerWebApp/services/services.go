package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/roast"
)

type Services struct {
	Roasts     *roast.Writer
	KioskToken string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Roasts: roast.NewWriter(roast.Config{
			Provider: env.Value("AI_PROVIDER", roast.Google, roast.ParseProvider),
			APIKey:   env.String("AI_API_KEY", ""),
			Model:    env.String("AI_MODEL", ""),
		}),
		KioskToken: env.String("KIOSK_TOKEN", ""),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
