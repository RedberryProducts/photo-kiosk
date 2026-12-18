package services

import (
	"context"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/cloud"
)

type Services struct {
	Server Server
	// Cloud talks to ServerWebApp: roasts, photos and the leaderboard.
	Cloud *cloud.Client
}

type Server struct {
	URL    string
	Token  string
	Socket string
}

func New(env *config.Env, app *laravel.App) Services {
	scheme := "ws"
	if env.String("REVERB_SCHEME", "http") == "https" {
		scheme = "wss"
	}
	server := Server{
		URL:   strings.TrimRight(env.String("SERVER_URL", ""), "/"),
		Token: env.String("KIOSK_TOKEN", ""),
		Socket: fmt.Sprintf("%s://%s:%d/app/%s?protocol=7&client=memogram-kiosk&version=1.0",
			scheme,
			env.String("REVERB_HOST", "localhost"),
			env.Int("REVERB_PORT", 8080),
			env.String("REVERB_APP_KEY", ""),
		),
	}

	return Services{
		Server: server,
		Cloud:  cloud.NewClient(server.URL, server.Token, int64(env.Int("KIOSK_EVENT_ID", 0))),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
