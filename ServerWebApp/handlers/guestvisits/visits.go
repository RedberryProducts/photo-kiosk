// Package guestvisits finds a guest's other visits, for "More from your night" under the face they picked.
package guestvisits

import (
	"strconv"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/gallerylist"
	"app/handlers/publicgallery"
	"app/models"
)

// shown is how many of the guest's other visits the visit page shows.
const shown = 3

// Index answers the guest's newest visits other than ?exclude= (a report number), how many there are, and the
// list of all of them. It is 404 unless the event has face search on and the guest is one of its guests.
func Index(r *web.Request) *web.Response {
	event, err := models.Events().FromRoute(r, "event")
	if err != nil {
		return web.Fail(err)
	}
	guest, err := strconv.ParseInt(r.PathValue("guest"), 10, 64)
	if err != nil || !event.FaceSearch {
		return web.Abort(404)
	}
	portrait, err := actions.GuestPortrait(r, event.ID, guest)
	if err != nil {
		return web.Fail(err)
	}
	if portrait == "" {
		// A guest merged into another since the page loaded is that other guest now.
		merged, ok, err := actions.MergedGuest(r, event.ID, guest)
		if err != nil {
			return web.Fail(err)
		}
		if !ok {
			return web.Abort(404)
		}
		guest = merged
	}

	list := gallerylist.FromRequest(r)
	list = gallerylist.List{View: gallerylist.CoverUp, Guest: &guest, Until: list.Until, Page: 1}
	filter := list.Filter(event.ID)
	if except, err := strconv.ParseInt(r.URL.Query().Get("exclude"), 10, 32); err == nil {
		filter.Except = int(except)
	}

	visits, total, err := actions.Visits(r, filter, 1)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"total":  total,
		"visits": publicgallery.Cards(list, event.Slug, visits[:min(shown, len(visits))]),
		"url":    list.GalleryURL(event.Slug),
	})
}
