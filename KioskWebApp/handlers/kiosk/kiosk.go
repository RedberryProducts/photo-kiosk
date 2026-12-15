package kiosk

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Kiosk", inertia.Props{
		"party": map[string]string{
			"tagline":      "PARTY · DEC 24 · 21:00 · ZECHE",
			"photoCaption": "my big break · zeche · 24.12.26",
		},
	})
}
