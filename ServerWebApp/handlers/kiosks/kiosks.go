// Package kiosks is the admin's list of kiosks: see them, register a new one, open its terminal.
package kiosks

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AccessAdmin); err != nil {
		return web.Fail(err)
	}

	kiosks, err := model.Query[models.Kiosk]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Kiosks", inertia.Props{"kiosks": kiosks})
}

type form struct {
	Name string `json:"name"`
}

func (f *form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

// Store registers a kiosk and shows its token once; only the token's hash is kept.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AccessAdmin); err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[form]()
	if err != nil {
		return web.Fail(err)
	}

	token := models.NewKioskToken()
	kiosk := models.Kiosk{Name: input.Name, TokenHash: models.HashKioskToken(token)}
	if err := model.Create(r, &kiosk); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "created", map[string]any{"id": kiosk.ID, "name": kiosk.Name, "token": token})

	return web.RedirectRoute("admin.kiosks")
}
