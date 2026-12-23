// Package selfiesearches lets a guest find the event's visits they are in from a selfie, while the event has face
// search on.
package selfiesearches

import (
	"context"
	"log/slog"
	"net/http"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/gallerylist"
	"app/jobs"
	"app/models"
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
	event, refused := searchableEvent(r)
	if refused != nil {
		return refused
	}
	form, err := r.Validate[StoreSelfieSearch]()
	if err != nil {
		return web.Fail(err)
	}

	id, err := actions.StartSelfieSearch(r, event.ID, form.Selfie)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.FindSelfie{SearchID: id}); err != nil {
		// No job will delete the selfie, so delete it now.
		if cleanup := actions.FailSelfieSearch(context.WithoutCancel(r), id); cleanup != nil {
			slog.ErrorContext(r, "A selfie couldn't be deleted after its search failed to start.", "error", cleanup)
		}
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"id": id, "status": actions.SelfieSearchPending}).WithStatus(http.StatusAccepted)
}

// Show answers the search's status and, once found, the list of the guest's visits. A search the cache no longer
// holds (expired, or never made) is 410, so the page offers to search again; a search of another event, or an ID
// that isn't one, is 404.
func Show(r *web.Request) *web.Response {
	event, refused := searchableEvent(r)
	if refused != nil {
		return refused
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
	if !ok {
		// Expired, or the cache lost it: the guest can simply search again.
		return web.Abort(http.StatusGone)
	}
	if search.EventID != event.ID {
		return web.Abort(http.StatusNotFound)
	}

	var url any
	if search.Status == actions.SelfieSearchFound {
		list := gallerylist.List{View: gallerylist.CoverUp, Guest: search.GuestID, Until: date.Now(r).UnixMilli(), Page: 1}
		url = list.GalleryURL(event.Slug)
	}

	return web.JSON(map[string]any{"status": search.Status, "url": url})
}

// searchableEvent is the route's event, or the response refusing it: 404 while its face search is off.
func searchableEvent(r *web.Request) (models.Event, *web.Response) {
	event, err := models.Events().FromRoute(r, "event")
	if err != nil {
		return event, web.Fail(err)
	}
	if !event.FaceSearch {
		return event, web.Abort(http.StatusNotFound)
	}
	return event, nil
}
