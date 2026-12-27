package kioskassignments

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type newAssignments struct {
	KioskIDs []int64 `json:"kiosk_ids"`
}

func (f *newAssignments) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.KioskIDs, rule.Required, rule.Max(100)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[newAssignments]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		event, err := models.Events().LockForUpdate().FromRoute(r.WithContext(ctx), "event")
		if err != nil {
			return err
		}

		return actions.AssignKiosks(ctx, event, form.KioskIDs)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.events.show", "event", r.PathValue("event"))
}

func Destroy(r *web.Request) *web.Response {
	assignmentID, err := r.PathInt("assignment")
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		event, err := models.Events().LockForUpdate().FromRoute(r.WithContext(ctx), "event")
		if err != nil {
			return err
		}

		now := date.Now(ctx).UTC()
		assignment := models.CurrentKioskAssignments(now).WhereEq("event_id", event.ID).WhereEq("id", assignmentID)
		ids, err := assignment.Pluck[int64](ctx, "kiosk_id")
		if err != nil {
			return err
		}
		if _, err := assignment.Update(ctx, db.Values{"detached_at": now}); err != nil {
			return err
		}
		return actions.NotifyAssignmentChange(ctx, ids...)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.events.show", "event", r.PathValue("event"))
}
