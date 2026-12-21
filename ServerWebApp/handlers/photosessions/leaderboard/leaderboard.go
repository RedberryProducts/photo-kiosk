// Package leaderboard serves a kiosk pages of the leaderboard of one of its
// photo sessions' events, with the places of the guests in that session.
package leaderboard

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/kiosk"
	"app/models"
)

type page struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
}

func (p *page) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Offset, rule.Min(0)),
		rule.Field(&p.Limit, rule.Min(1), rule.Max(50)),
	)
}

// Show answers from the session's own event, so a turn's board still shows
// when the kiosk's assignment ends while the guest waits for it.
func Show(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.PhotoSession](r, "session")
	if err != nil {
		return web.Fail(err)
	}
	if session.KioskID != kiosk.Current(r).ID {
		return web.Abortf(http.StatusForbidden, "This photo session belongs to another kiosk.")
	}

	query := page{Limit: 5}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	board, err := actions.KioskBoard(r, session, query.Offset, query.Limit)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(board)
}
