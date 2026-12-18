package demo

import (
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

type sharedPhoto struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
}

var roast = []string{"You booked a meeting.", "About having fewer meetings.", "Every Monday."}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Gallery", inertia.Props{
		"photos": []sharedPhoto{
			{URL: urls.To(r, "/gallery/demo/before.jpg"), Filename: "before.jpg"},
			{URL: urls.To(r, "/gallery/demo/after.jpg"), Filename: "after.jpg"},
		},
		"roast": roast,
	})
}
