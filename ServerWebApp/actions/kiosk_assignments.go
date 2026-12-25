package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

const assignmentDuration = 72 * time.Hour

func ActiveEventID(ctx context.Context, kioskID int64) (*int64, error) {
	now := date.Now(ctx).UTC()
	rows, err := db.Select[struct{ EventID int64 }](ctx, `
		select a.event_id
		from kiosk_assignments a
		join events e on e.id = a.event_id
		where a.kiosk_id = ? and a.detached_at is null and a.expires_at > ?
		and e.deleted_at is null and e.starts_at <= ? and e.ends_at > ?
	`, kioskID, now, now, now)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0].EventID, nil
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
		if _, err := db.Exec(ctx, `
			update kiosk_assignments set detached_at = expires_at
			where kiosk_id = ? and detached_at is null and expires_at <= ?
		`, kiosk.ID, now); err != nil {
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

	return nil
}

// RescheduleKioskAssignments runs inside the caller's transaction with the event locked.
func RescheduleKioskAssignments(ctx context.Context, event models.Event, startsAt, endsAt time.Time) error {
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

	// Only current assignments follow a changed end date. History must not reopen.
	_, err := db.Exec(ctx, `
		update kiosk_assignments
		set expires_at = least(assigned_at + make_interval(secs => ?), greatest(?::timestamp, ?::timestamp))
		where event_id = ? and detached_at is null and expires_at > ?
	`, assignmentDuration.Seconds(), endsAt, now, event.ID, now)
	return err
}

func AvailableKiosks(ctx context.Context, now time.Time) ([]models.Kiosk, error) {
	return db.Select[models.Kiosk](ctx, `
		select kiosks.id, kiosks.name, kiosks.created_at, kiosks.updated_at
		from kiosks
		where kiosks.deleted_at is null and not exists (
			select 1 from kiosk_assignments
			where kiosk_id = kiosks.id and detached_at is null and expires_at > ?
		)
		order by kiosks.name, kiosks.id
	`, now)
}

func assignmentError(field, message string) error {
	var invalid validation.Errors
	invalid.Add(field, message)
	return &web.InputError{Fields: invalid}
}

// EventAtCapture uses assignment history so a delayed upload can't follow a booth to its next party.
func EventAtCapture(ctx context.Context, kioskID int64, at time.Time) (*int64, error) {
	rows, err := db.Select[struct{ EventID int64 }](ctx, `
		select a.event_id
		from kiosk_assignments a
		join events e on e.id = a.event_id
		where a.kiosk_id = ? and a.assigned_at <= ? and a.expires_at > ?
		and (a.detached_at is null or a.detached_at > ?)
		and e.deleted_at is null and e.starts_at <= ? and e.ends_at > ?
	`, kioskID, at, at, at, at, at)
	if err != nil || len(rows) != 1 {
		return nil, err
	}
	return &rows[0].EventID, nil
}
