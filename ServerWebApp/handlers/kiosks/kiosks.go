package kiosks

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type kioskForm struct {
	Name string `json:"name"`
}

func (f *kioskForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)))
}

func Index(r *web.Request) *web.Response {
	kiosks, err := models.Kiosks().OrderBy("name").OrderBy("id").Get(r)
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
	form, err := r.Validate[kioskForm]()
	if err != nil {
		return web.Fail(err)
	}

	token := models.NewKioskToken()
	kiosk := models.Kiosk{Name: form.Name, TokenHash: models.HashKioskToken(token)}
	if err := model.Create(r, &kiosk); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "kiosk_token", token)
	return web.RedirectRoute("admin.kiosks.index")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("kiosk")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[kioskForm]()
	if err != nil {
		return web.Fail(err)
	}

	updated, err := models.Kiosks().WhereEq("id", id).Update(r, db.Values{"name": form.Name})
	if err != nil {
		return web.Fail(err)
	}
	if updated == 0 {
		return web.Abort(http.StatusNotFound)
	}

	inertia.Flash(r, "kiosk_notice", fmt.Sprintf("Kiosk renamed to %s.", form.Name))
	return web.RedirectRoute("admin.kiosks.index")
}

func Destroy(r *web.Request) *web.Response {
	var name string
	err := db.Transaction(r, func(ctx context.Context) error {
		kiosk, err := models.Kiosks().LockForUpdate().FromRoute(r.WithContext(ctx), "kiosk")
		if err != nil {
			return err
		}

		// Soft delete: the token stops working at once, while its photos and sessions stay reachable.
		now := date.Now(ctx).UTC()
		kiosk.DeletedAt = &now
		if err := model.Save(ctx, &kiosk); err != nil {
			return err
		}
		name = kiosk.Name
		if err := actions.NotifyAssignmentChange(ctx, kiosk.ID); err != nil {
			return err
		}

		_, err = models.OpenKioskAssignments().WhereEq("kiosk_id", kiosk.ID).
			Update(ctx, db.Values{"detached_at": db.Raw("least(expires_at, ?::timestamp)", now)})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "kiosk_notice", fmt.Sprintf("%s was deleted.", name))
	return web.RedirectRoute("admin.kiosks.index")
}
