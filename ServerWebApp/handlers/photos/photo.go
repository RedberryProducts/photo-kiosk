package photos

import (
	"app/actions"
	"app/jobs"

	"go.laravel.com/queue"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePhoto]()
	if err != nil {
		return web.Fail(err)
	}

	inputPhoto := actions.StorePhotoInput{
		Photo:         form.Photo,
		KioskID:       1, // for now
		EventID:       form.EventID,
		ClientPhotoID: form.ClientPhotoID,
		CapturedAt:    form.CapturedAt,
	}

	photo, err := actions.StorePhoto(r, inputPhoto)
	if err != nil {
		return web.Fail(err)
	}

	// A re-sent photo queues it again, which retries a recognition that failed...
	if form.Leaderboard == nil || *form.Leaderboard {
		if _, err := queue.Dispatch(r, jobs.RecognizeFaces{PhotoID: photo.ID}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{"data": photo})
}
