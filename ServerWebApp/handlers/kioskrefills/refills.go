// Package kioskrefills lets an administrator reset a kiosk's printed count after loading new paper.
package kioskrefills

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	kiosk, err := model.Query[models.Kiosk]().FromRoute(r, "kiosk")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Exec(r,
		"update kiosks set printed_count = 0, low_paper_notified_at = null, updated_at = now() where id = ?", kiosk.ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "kiosk_notice", fmt.Sprintf("Paper count reset for %s.", kiosk.Name))
	return web.RedirectRoute("admin.kiosks.index")
}
