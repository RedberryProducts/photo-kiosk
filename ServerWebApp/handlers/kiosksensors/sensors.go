package kiosksensors

import (
	"app/models"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type sensorForm struct {
	SensorEnabled *bool `json:"sensor_enabled"`
}

func (f *sensorForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.SensorEnabled, rule.Required, rule.Boolean))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[sensorForm]()
	if err != nil {
		return web.Fail(err)
	}

	target, err := models.Kiosks().FromRoute(r, "kiosk")
	if err != nil {
		return web.Fail(err)
	}
	target.SensorEnabled = *form.SensorEnabled

	err = model.Save(r, &target)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.kiosks.index")
}
