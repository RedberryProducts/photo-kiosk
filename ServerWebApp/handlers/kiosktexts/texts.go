// Package kiosktexts lets an administrator check that a kiosk's low-paper SMS number works.
package kiosktexts

import (
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/sms"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

// Show sends one test text right away. It is a GET so it can be opened from the address bar; the route throttles it.
func Show(r *web.Request) *web.Response {
	kiosk, err := model.Query[models.Kiosk]().FromRoute(r, "kiosk")
	if err != nil {
		return web.Fail(err)
	}

	phones := kiosk.SMSPhones.V
	if len(phones) == 0 {
		inertia.Flash(r, "kiosk_notice", fmt.Sprintf("%s has no SMS number yet.", kiosk.Name))
		return web.RedirectRoute("admin.kiosks.index")
	}
	for _, phone := range phones {
		if err := sms.To(phone).Send(r, jobs.TestText(kiosk)); err != nil {
			r.Report(fmt.Errorf("sending a test SMS for kiosk %d: %w", kiosk.ID, err))
			inertia.Flash(r, "kiosk_notice", fmt.Sprintf("The test SMS to %s could not be sent: %v", phone, err))
			return web.RedirectRoute("admin.kiosks.index")
		}
	}
	inertia.Flash(r, "kiosk_notice", fmt.Sprintf("Test SMS sent to %s.", strings.Join(phones, ", ")))

	return web.RedirectRoute("admin.kiosks.index")
}
