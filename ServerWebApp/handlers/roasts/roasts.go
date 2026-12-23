package roasts

import (
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/roast"
	"app/services"
)

type StoreRoast struct {
	Theme string   `json:"theme"`
	Scene string   `json:"scene"`
	Shape string   `json:"shape"`
	Avoid []string `json:"avoid"`
}

func (f *StoreRoast) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Theme, rule.Required, rule.In(roast.Themes...)),
		rule.Field(&f.Scene, rule.Max(80)),
		rule.Field(&f.Shape, rule.In(append([]string{""}, roast.Shapes...)...)),
		rule.Field(&f.Avoid, rule.Max(10), rule.Each(rule.Required, rule.Max(200))),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRoast]()
	if err != nil {
		return web.Fail(err)
	}

	writer := services.From(r).Roasts
	seed := roast.Seed{
		Theme: form.Theme,
		Scene: form.Scene,
		Shape: form.Shape,
		Avoid: form.Avoid,
	}
	start := time.Now()

	packet, err := writer.Write(r, seed)
	took := slog.Int64("ms", time.Since(start).Milliseconds())
	if err != nil {
		slog.WarnContext(r, "The kiosk gets a fallback roast.", "model", writer.Model(), "seed", seed, took, "error", err)

		return web.JSON(map[string]string{"message": "No roast this time."}).WithStatus(http.StatusServiceUnavailable)
	}

	slog.InfoContext(r, "Roast written.", "model", writer.Model(), "seed", seed, took, "roast", packet)

	return web.JSON(packet)
}
