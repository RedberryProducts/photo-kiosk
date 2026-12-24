package kioskprinting

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type printingForm struct {
	Mode string `json:"mode"`
}

func (f *printingForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Mode, rule.Required, rule.In("on", "off")))
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("kiosk")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[printingForm]()
	if err != nil {
		return web.Fail(err)
	}
	updated, err := models.Kiosks().WhereEq("id", id).Update(r, db.Values{"printing_disabled": form.Mode == "off"})
	if err != nil {
		return web.Fail(err)
	}
	if updated == 0 {
		return web.Abort(http.StatusNotFound)
	}
	return web.RedirectRoute("admin.kiosks.index")
}
