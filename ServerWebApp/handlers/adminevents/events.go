package adminevents

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

type eventFields struct {
	Name     string    `json:"name"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	KioskIDs []int64   `json:"kiosk_ids"`
	// FaceSearch lets guests pick their face or send a selfie to find their photos.
	FaceSearch bool `json:"face_search"`
	// IsMain makes this the event the landing page opens, in place of the current one. The edit form sends it only
	// when the admin changed it, so a form opened before another admin's choice doesn't undo that choice.
	IsMain *bool `json:"is_main"`
}

func (f *eventFields) marksMain() bool {
	return f.IsMain != nil && *f.IsMain
}

func (f *eventFields) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.EndsAt, rule.Required, rule.After(&f.StartsAt)),
		rule.Field(&f.KioskIDs, rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	events, err := models.Events().Latest("starts_at").Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Events/Index", inertia.Props{"events": events, "now": date.Now(r).UTC()})
}

func Create(r *web.Request) *web.Response {
	kiosks, err := actions.AvailableKiosks(r, date.Now(r).UTC())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Events/Editor", inertia.Props{"available_kiosks": kiosks})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[eventFields]()
	if err != nil {
		return web.Fail(err)
	}

	event := models.Event{
		Name: form.Name, StartsAt: form.StartsAt.UTC(), EndsAt: form.EndsAt.UTC(), FaceSearch: form.FaceSearch,
		IsMain: form.marksMain(),
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if form.marksMain() {
			if err := actions.ReplaceMainEvent(ctx); err != nil {
				return err
			}
		}
		slug, err := models.UniqueEventSlug(ctx, form.Name)
		if err != nil {
			return err
		}
		event.Slug = slug
		if err := model.Create(ctx, &event); err != nil {
			return err
		}

		return actions.AssignKiosks(ctx, event, form.KioskIDs)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.events.show", "event", event.ID)
}

func Show(r *web.Request) *web.Response {
	event, err := models.Events().FromRoute(r, "event")
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r).UTC()
	assignments, err := model.Query[models.KioskAssignment]().WhereEq("event_id", event.ID).
		With("kiosk").Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	kiosks, err := actions.AvailableKiosks(r, now)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Events/Show", inertia.Props{
		"event": event, "assignments": assignments, "available_kiosks": kiosks, "now": now,
	})
}

func Edit(r *web.Request) *web.Response {
	event, err := models.Events().FromRoute(r, "event")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Events/Editor", inertia.Props{"event": event})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[eventFields]()
	if err != nil {
		return web.Fail(err)
	}

	turnedOn := false
	event, err := db.TransactionValue(r, func(ctx context.Context) (models.Event, error) {
		if form.marksMain() {
			if err := actions.ReplaceMainEvent(ctx); err != nil {
				return models.Event{}, err
			}
		}
		event, err := models.Events().LockForUpdate().FromRoute(r.WithContext(ctx), "event")
		if err != nil {
			return event, err
		}
		turnedOn = form.FaceSearch && !event.FaceSearch
		if event.FaceSearch && !form.FaceSearch {
			// Guests agreed to face search only for as long as it's on.
			if err := actions.ForgetFaces(ctx, event.ID); err != nil {
				return event, err
			}
		}

		startsAt := form.StartsAt.UTC()
		endsAt := form.EndsAt.UTC()
		if err := actions.RescheduleKioskAssignments(ctx, event, startsAt, endsAt); err != nil {
			return event, err
		}

		event.Name = form.Name
		event.StartsAt = startsAt
		event.EndsAt = endsAt
		event.FaceSearch = form.FaceSearch
		if form.IsMain != nil {
			event.IsMain = *form.IsMain
		}
		if err := model.Save(ctx, &event); err != nil {
			return event, err
		}

		return event, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if turnedOn {
		if err := recognizeEventPhotos(r, event.ID); err != nil {
			return web.Fail(err)
		}
	}

	return web.RedirectRoute("admin.events.show", "event", event.ID)
}

// recognizeEventPhotos queues the photos the event took while its face search was off.
func recognizeEventPhotos(ctx context.Context, eventID int64) error {
	ids, err := actions.PhotosToRecognize(ctx, eventID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := queue.Dispatch(ctx, jobs.RecognizeFaces{PhotoID: id}); err != nil {
			return err
		}
	}

	return nil
}

func Destroy(r *web.Request) *web.Response {
	err := db.Transaction(r, func(ctx context.Context) error {
		event, err := models.Events().LockForUpdate().FromRoute(r.WithContext(ctx), "event")
		if err != nil {
			return err
		}

		now := date.Now(ctx).UTC()
		event.DeletedAt = &now
		event.IsMain = false
		if err := model.Save(ctx, &event); err != nil {
			return err
		}
		if err := actions.ForgetFaces(ctx, event.ID); err != nil {
			return err
		}

		if err := actions.NotifyAssignedKiosks(ctx, event.ID); err != nil {
			return err
		}
		_, err = models.OpenKioskAssignments().WhereEq("event_id", event.ID).
			Update(ctx, db.Values{"detached_at": db.Raw("least(expires_at, ?::timestamp)", now)})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.events.index")
}
