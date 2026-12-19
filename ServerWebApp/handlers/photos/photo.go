package photos

import (
	"net/http"

	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/kiosk"
	"app/jobs"
)

func Store(r *web.Request) *web.Response {
	kioskID := kiosk.Current(r).ID
	eventID, err := actions.ActiveEventID(r, kioskID)
	if err != nil {
		return web.Fail(err)
	}
	if eventID == nil {
		return web.Abortf(http.StatusForbidden, "This kiosk has no active event assignment.")
	}

	form, err := r.Validate[StorePhoto]()
	if err != nil {
		return web.Fail(err)
	}
	if form.EventID != *eventID {
		return web.Abortf(http.StatusForbidden, "This kiosk is not assigned to the requested event.")
	}

	photo, err := actions.StorePhoto(r, actions.StorePhotoInput{
		Photo:         form.Photo,
		KioskID:       kioskID,
		EventID:       *eventID,
		ClientPhotoID: form.ClientPhotoID,
		CapturedAt:    form.CapturedAt,
	})
	if err != nil {
		return web.Fail(err)
	}
	if photo.EventID != *eventID {
		return web.Abortf(http.StatusConflict, "This photo ID was already used for a different event.")
	}

	// A re-sent photo queues it again, which retries a recognition that failed...
	if form.Leaderboard == nil || *form.Leaderboard {
		if _, err := queue.Dispatch(r, jobs.RecognizeFaces{PhotoID: photo.ID}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{"data": photo})
}
