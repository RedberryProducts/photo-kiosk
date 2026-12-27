package bootstrap

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/jobs"
	"app/listeners"
	"app/resources"
	"app/routes"
	"app/services"
	"app/terminal"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Ticks: []laravel.Tick{
			terminal.Tick,
			{
				Name:        "photo-uploads",
				Every:       time.Minute,
				Immediately: true,
				When:        func(host laravel.Host) bool { return host.IsServer() },
				Run:         func(ctx context.Context) error { return services.From(ctx).Photos.Retry(ctx) },
			},
		},

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
