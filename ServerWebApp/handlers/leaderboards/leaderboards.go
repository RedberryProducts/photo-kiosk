package leaderboards

import (
	"strings"
	"uuid"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
)

// Page asks for a page of the leaderboard, and the places of the guests in
// a kiosk turn's photos.
type Page struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
	// The kiosk's IDs of the turn's photos, separated by commas.
	Photos string `json:"photos"`
}

func (p *Page) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Offset, rule.Min(0)),
		rule.Field(&p.Limit, rule.Min(1), rule.Max(50)),
	)
}

func (p *Page) photoIDs() []uuid.UUID {
	var ids []uuid.UUID
	for _, part := range strings.Split(p.Photos, ",") {
		if id, err := uuid.Parse(strings.TrimSpace(part)); err == nil {
			ids = append(ids, id)
		}
	}

	return ids
}

// Show is the event's public leaderboard: a page for a screen at the venue,
// and JSON for the kiosk, which shows it when a turn ends.
func Show(r *web.Request) *web.Response {
	eventID, err := r.PathInt("event")
	if err != nil {
		return web.Fail(err)
	}

	if !r.ExpectsJSON() {
		guests, err := actions.Leaderboard(r, eventID, 0, 100)
		if err != nil {
			return web.Fail(err)
		}

		return inertia.Render("Leaderboard", inertia.Props{"guests": guests})
	}

	page := Page{Limit: 5}
	if err := r.QueryInto(&page); err != nil {
		return web.Fail(err)
	}
	guests, err := actions.Leaderboard(r, eventID, page.Offset, page.Limit)
	if err != nil {
		return web.Fail(err)
	}
	total, err := actions.LeaderboardSize(r, eventID)
	if err != nil {
		return web.Fail(err)
	}
	photos := page.photoIDs()
	inPhotos, err := actions.GuestsInPhotos(r, eventID, photos)
	if err != nil {
		return web.Fail(err)
	}
	waiting, err := actions.PhotosWaiting(r, eventID, photos)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": guests, "total": total, "in_photos": inPhotos, "waiting": waiting})
}
