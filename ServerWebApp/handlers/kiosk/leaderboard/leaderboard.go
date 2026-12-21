// Package leaderboard serves a kiosk pages of its event's leaderboard, with
// the places of the guests in its own turn's photos.
package leaderboard

import (
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/kiosk"
)

type page struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
	// The kiosk's IDs of the turn's photos, separated by commas.
	Photos string `json:"photos"`
}

func (p *page) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Offset, rule.Min(0)),
		rule.Field(&p.Limit, rule.Min(1), rule.Max(50)),
	)
}

// maxPhotos is the most turn photos one request may name; a turn has two.
const maxPhotos = 10

func (p *page) photoIDs() []uuid.UUID {
	var ids []uuid.UUID
	for _, part := range strings.Split(p.Photos, ",") {
		if id, err := uuid.Parse(strings.TrimSpace(part)); err == nil && len(ids) < maxPhotos {
			ids = append(ids, id)
		}
	}

	return ids
}

// Show answers only for the event the kiosk is assigned to now.
func Show(r *web.Request) *web.Response {
	eventID, err := r.PathInt("event")
	if err != nil {
		return web.Fail(err)
	}
	active, err := actions.ActiveEventID(r, kiosk.Current(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if active == nil || *active != eventID {
		return web.Abortf(http.StatusForbidden, "This kiosk is not assigned to the requested event.")
	}

	query := page{Limit: 5}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	answer, err := actions.KioskBoard(r, eventID, query.Offset, query.Limit, query.photoIDs())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(answer)
}
