// Package kioskreboots lets an administrator reboot a kiosk.
package kioskreboots

import (
	"fmt"

	"go.laravel.com/broadcast"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/kiosk"
	"app/models"
)

// Event is the name the kiosk listens for. It must not start with "client-":
// Reverb lets browsers send those, while any other name can only come from this server.
const Event = "kiosk.reboot"

func Store(r *web.Request) *web.Response {
	target, err := model.Query[models.Kiosk]().FromRoute(r, "kiosk")
	if err != nil {
		return web.Fail(err)
	}

	// Sent without the queue: a retried job could reboot the kiosk long after the admin asked.
	channel := broadcast.Private(kiosk.Channel(target.ID))
	if err := broadcast.SendNow(r, channel, Event, map[string]any{}); err != nil {
		r.Report(fmt.Errorf("sending a reboot to kiosk %d: %w", target.ID, err))
		return web.Invalid("reboot", "The reboot could not be sent. Try again.")
	}

	inertia.Flash(r, "kiosk_notice", fmt.Sprintf("Reboot sent to %s. If it is offline, nothing will happen.", target.Name))
	return web.RedirectRoute("admin.kiosks.index")
}
