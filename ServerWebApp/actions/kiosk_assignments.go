package actions

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

const assignmentDuration = 72 * time.Hour

func ActiveEventID(ctx context.Context, kioskID int64) (*int64, error) {
	return ActiveEventForCapture(ctx, kioskID, date.Now(ctx).UTC())
}

// ActiveEventForCapture requires the same assignment to cover capture and
// upload. A queued visit must never follow a kiosk to its next event.
func ActiveEventForCapture(ctx context.Context, kioskID int64, capturedAt time.Time) (*int64, error) {
	first, last := capturedAt, date.Now(ctx).UTC()
	if first.After(last) {
		first, last = last, first
	}
	eventIDs, err := models.CurrentKioskAssignments(last).
		WhereEq("kiosk_id", kioskID).
		WhereLe("assigned_at", first).
		HasWhere("event", func(q *model.Builder[models.Event]) *model.Builder[models.Event] {
			return q.WhereNull("deleted_at").WhereLe("starts_at", first).WhereGt("ends_at", last)
		}).
		Pluck[int64](ctx, "event_id")
	if err != nil || len(eventIDs) != 1 {
		return nil, err
	}
	return &eventIDs[0], nil
}

// AssignKiosks runs inside the caller's transaction with the event locked (or newly created).
func AssignKiosks(ctx context.Context, event models.Event, kioskIDs []int64) error {
	if len(kioskIDs) == 0 {
		return nil
	}

	// A stable lock order prevents competing bulk assignments from deadlocking.
	kiosks, err := models.Kiosks().WhereIn("id", kioskIDs).OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return err
	}
	if len(kiosks) != len(kioskIDs) {
		return assignmentError("kiosk_ids", "Select existing kiosks only once.")
	}

	now := date.Now(ctx).UTC()
	if !now.Before(event.EndsAt) {
		return assignmentError("kiosk_ids", "Kiosks can only be assigned to upcoming or ongoing events.")
	}

	expiresAt := now.Add(assignmentDuration)
	if event.EndsAt.Before(expiresAt) {
		expiresAt = event.EndsAt
	}
	precision := db.From(ctx).TimePrecision()
	if !event.StartsAt.Truncate(precision).Before(expiresAt.Truncate(precision)) {
		return assignmentError("kiosk_ids", "Assign kiosks less than 72 hours before the event starts.")
	}

	for _, kiosk := range kiosks {
		// Expired rows already count as history. Close them before inserting a new reservation.
		if _, err := models.OpenKioskAssignments().WhereEq("kiosk_id", kiosk.ID).WhereLe("expires_at", now).
			Update(ctx, db.Values{"detached_at": db.Raw("expires_at")}); err != nil {
			return err
		}

		result, err := db.Exec(ctx, `
			insert into kiosk_assignments (event_id, kiosk_id, assigned_at, expires_at)
			values (?, ?, ?, ?)
			on conflict (kiosk_id) where detached_at is null do nothing
			`, event.ID, kiosk.ID, now, expiresAt)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count == 0 {
			return assignmentError("kiosk_ids", fmt.Sprintf("%s is already assigned to an event.", kiosk.Name))
		}
	}

	return NotifyAssignmentChange(ctx, kioskIDs...)
}

// Notifications only prompt a fresh check. A missed broadcast must not undo an assignment.
func NotifyAssignmentChange(ctx context.Context, ids ...int64) error {
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		for _, id := range ids {
			if err := broadcast.Send(ctx, broadcast.Private(models.KioskChannel(id)), "kiosk.assignment.changed", map[string]any{}); err != nil {
				slog.WarnContext(ctx, "Could not notify kiosk of assignment change", "kiosk_id", id, "error", err)
			}
		}
		return nil
	})
}

// Notify before changing the dates or detaching rows so newly inactive kiosks also hear about it.
func NotifyAssignedKiosks(ctx context.Context, eventID int64) error {
	ids, err := models.CurrentKioskAssignments(date.Now(ctx).UTC()).WhereEq("event_id", eventID).Pluck[int64](ctx, "kiosk_id")
	if err != nil {
		return err
	}
	return NotifyAssignmentChange(ctx, ids...)
}

// RescheduleKioskAssignments runs inside the caller's transaction with the event locked.
func RescheduleKioskAssignments(ctx context.Context, event models.Event, startsAt, endsAt time.Time) error {
	if startsAt.Equal(event.StartsAt) && endsAt.Equal(event.EndsAt) {
		return nil
	}
	now := date.Now(ctx).UTC()
	if !startsAt.Equal(event.StartsAt) {
		expiresBeforeStart, err := models.CurrentKioskAssignments(now).WhereEq("event_id", event.ID).
			Where("assigned_at", "<=", startsAt.Add(-assignmentDuration)).Exists(ctx)
		if err != nil {
			return err
		}
		if expiresBeforeStart {
			return assignmentError("starts_at", "The event must start before its kiosk assignments expire. Detach the affected kiosks to move the start later.")
		}
	}

	if err := NotifyAssignedKiosks(ctx, event.ID); err != nil {
		return err
	}
	// Only current assignments follow a changed end date. History must not reopen.
	_, err := models.CurrentKioskAssignments(now).WhereEq("event_id", event.ID).
		Update(ctx, db.Values{"expires_at": db.Raw(
			"least(assigned_at + make_interval(secs => ?), greatest(?::timestamp, ?::timestamp))",
			assignmentDuration.Seconds(), endsAt, now,
		)})
	return err
}

func AvailableKiosks(ctx context.Context, now time.Time) ([]models.Kiosk, error) {
	reserved := models.CurrentKioskAssignments(now).Select("kiosk_id")
	return models.Kiosks().WhereNotIn("id", reserved).
		OrderBy("name").OrderBy("id").
		Select("id", "name", "created_at", "updated_at").Get[models.Kiosk](ctx)
}

func assignmentError(field, message string) error {
	var invalid validation.Errors
	invalid.Add(field, message)
	return &web.InputError{Fields: invalid}
}
