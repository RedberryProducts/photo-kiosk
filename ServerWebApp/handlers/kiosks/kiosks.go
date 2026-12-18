package kiosks

import (
	"crypto/rand"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type newKiosk struct {
	Name string `json:"name"`
}

func (f *newKiosk) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)))
}

func Index(r *web.Request) *web.Response {
	kiosks, err := model.Query[models.Kiosk]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	assignments, err := models.CurrentKioskAssignments(date.Now(r).UTC()).With("event").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Kiosks", inertia.Props{"kiosks": kiosks, "assignments": assignments})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[newKiosk]()
	if err != nil {
		return web.Fail(err)
	}

	token := "pk_" + rand.Text() + rand.Text()
	kiosk := models.Kiosk{Name: form.Name, TokenHash: models.KioskTokenHash(token)}
	if err := model.Create(r, &kiosk); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "kiosk_token", token)
	return web.RedirectRoute("admin.kiosks.index")
}
