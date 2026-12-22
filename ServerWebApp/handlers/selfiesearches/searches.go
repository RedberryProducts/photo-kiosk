// Package selfiesearches lets someone with a gallery link find the event's photos they are in from a selfie.
package selfiesearches

import (
	"log/slog"
	"net/http"
	"uuid"

	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
)

type StoreSelfieSearch struct {
	Selfie *web.Upload `json:"selfie"`
}

func (f *StoreSelfieSearch) Rules(*web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Selfie, rule.Required, rule.Max(10*1024), rule.Mimes("image/jpeg", "image/png")),
	), nil
}

// Store answers 202 with the search's ID; the page asks Show for the answer.
func Store(r *web.Request) *web.Response {
	session, err := actions.SharedPhotoSession(r, r.PathValue("share_token"))
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreSelfieSearch]()
	if err != nil {
		return web.Fail(err)
	}

	id, err := actions.StartSelfieSearch(r, session.EventID, form.Selfie)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.FindSelfie{SearchID: id}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"id": id, "status": actions.SelfieSearchPending}).WithStatus(http.StatusAccepted)
}

// Show answers 404 for a search of another event, as for one that never existed.
func Show(r *web.Request) *web.Response {
	session, err := actions.SharedPhotoSession(r, r.PathValue("share_token"))
	if err != nil {
		return web.Fail(err)
	}
	id, err := uuid.Parse(r.PathValue("search"))
	if err != nil {
		slog.DebugContext(r, "Could not parse the selfie search.", "error", err)
		return web.Abort(http.StatusNotFound)
	}
	search, ok, err := actions.SelfieSearchOf(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !ok || search.EventID != session.EventID {
		return web.Abort(http.StatusNotFound)
	}

	found := []actions.FoundPhoto{}
	if search.Status == actions.SelfieSearchFound {
		photos, err := actions.GuestPhotos(r, session.EventID, *search.GuestID)
		if err != nil {
			return web.Fail(err)
		}
		if found, err = actions.FoundPhotos(r, photos, actions.SharedLinkLifetime(r, session)); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{"status": search.Status, "photos": found})
}
