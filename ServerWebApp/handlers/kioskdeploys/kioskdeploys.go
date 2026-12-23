// Package kioskdeploys lets an administrator deploy the latest release to a kiosk.
package kioskdeploys

import (
	"fmt"

	"go.laravel.com/broadcast"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/kiosk"
	"app/models"
)

// Event is the name the kiosk listens for. It must not start with "client-":
// Reverb lets browsers send those, while any other name can only come from this server.
const Event = "kiosk.deploy"

func Store(r *web.Request) *web.Response {
	target, err := models.Kiosks().FromRoute(r, "kiosk")
	if err != nil {
		return web.Fail(err)
	}

	// Sent without the queue: a retried job could deploy in the middle of an event, long after the admin asked.
	channel := broadcast.Private(kiosk.Channel(target.ID))
	if err := broadcast.SendNow(r, channel, Event, map[string]any{}); err != nil {
		r.Report(fmt.Errorf("sending a deploy to kiosk %d: %w", target.ID, err))
		return web.Invalid("deploy", "The deploy could not be sent. Try again.")
	}

	inertia.Flash(r, "kiosk_notice", fmt.Sprintf("Deploy sent to %s. If it is offline, nothing will happen.", target.Name))
	return web.RedirectRoute("admin.kiosks.index")
}
