package leaderboards

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show is the event's public leaderboard, for a screen at the venue. It only
// ever renders the page: what a kiosk reads about its own turns is behind
// kiosk authentication, in the kiosk API.
func Show(r *web.Request) *web.Response {
	eventID, err := r.PathInt("event")
	if err != nil {
		return web.Fail(err)
	}
	exists, err := models.Events().WhereEq("id", eventID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.Abort(http.StatusNotFound)
	}

	guests, err := actions.Leaderboard(r, eventID, 0, 100)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Leaderboard", inertia.Props{"guests": guests})
}
