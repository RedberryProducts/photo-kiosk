package actions

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// StartPhotoSession creates the session unless its ID exists, and returns the stored row either way.
// A concurrent retry loses the insert instead of failing on the primary key.
func StartPhotoSession(ctx context.Context, id uuid.UUID, kioskID, eventID int64, token *string) (models.PhotoSession, bool, error) {
	now := date.Now(ctx).UTC()
	inserted, err := db.Table("photo_sessions").InsertOrIgnore(ctx, db.Values{
		"id": id, "kiosk_id": kioskID, "event_id": eventID, "status": models.PhotoSessionInProgress,
		"share_token": token, "created_at": now, "updated_at": now,
	})
	if err != nil {
		return models.PhotoSession{}, false, err
	}

	session, err := model.Find[models.PhotoSession](ctx, id)
	return session, inserted == 1, err
}

const sessionGalleryLifetime = 30 * 24 * time.Hour

var ErrPhotoSessionIncomplete = errors.New("photo session is missing photos")

var ErrPhotoSessionAbandoned = errors.New("photo session was abandoned")

// Offline visits reserve their public token at start. They can resume after
// an extended outage, even if the unfinished visit's face data has expired.
func OfflineVisit(session models.PhotoSession) bool {
	return session.ShareToken != nil && *session.ShareToken == "k-"+session.ID.String()
}

// OfflineFacesExpired identifies visits whose unfinished face data may have been purged.
func OfflineFacesExpired(session models.PhotoSession, now time.Time) bool {
	return OfflineVisit(session) && !session.CreatedAt.After(now.Add(-unfinishedFor))
}

func PhotoSessionAbandoned(ctx context.Context, session models.PhotoSession) bool {
	return session.Status != models.PhotoSessionCompleted && !OfflineVisit(session) &&
		!session.CreatedAt.After(date.Now(ctx).UTC().Add(-unfinishedFor))
}

// CompletePhotoSession closes the session once every slot holds a photo and keeps the roast the guest saw, with the
// rest of its damage report. Completing it again returns it unchanged, so a retry gets the same links and roast;
// only what an older server left out of a visit it completed is filled in (catchUp).
func CompletePhotoSession(ctx context.Context, id uuid.UUID, roast string, damage *models.Damage) (models.PhotoSession, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.PhotoSession, error) {
		eventID, err := model.Query[models.PhotoSession]().WhereEq("id", id).Value[int64](ctx, "event_id")
		if err != nil {
			return models.PhotoSession{}, err
		}
		// The event's numbering lock comes before the visit's row, in the order NumberUnnumberedVisits takes them, so
		// the two never wait on each other.
		if err := lockNumbering(ctx, eventID); err != nil {
			return models.PhotoSession{}, err
		}
		session, err := model.Query[models.PhotoSession]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return session, err
		}
		if session.Status == models.PhotoSessionCompleted {
			return session, catchUp(ctx, &session, damage)
		}
		if PhotoSessionAbandoned(ctx, session) {
			return session, ErrPhotoSessionAbandoned
		}

		photos, err := model.Query[models.Photo]().WhereEq("photo_session_id", id).Count(ctx)
		if err != nil {
			return session, err
		}
		if photos < models.PhotoSessionSize {
			return session, ErrPhotoSessionIncomplete
		}

		number, err := nextReportNumber(ctx, session.EventID)
		if err != nil {
			return session, err
		}

		now := date.Now(ctx).UTC()
		if OfflineFacesExpired(session, now) {
			// Serialize with expiry. Photos with retained faces must not be recognized twice.
			if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?)", eventID); err != nil {
				return session, err
			}
			retained := model.Query[models.PhotoFace]().WhereEq("event_id", eventID).Select("photo_id")
			if _, err := model.Query[models.Photo]().WhereEq("photo_session_id", id).WhereNotIn("id", retained).Update(ctx, db.Values{"recognized_at": nil, "recognition_requeues": 0}); err != nil {
				return session, err
			}
		}
		expiresAt := now.Add(sessionGalleryLifetime)
		if session.ShareToken == nil {
			token := rand.Text()
			session.ShareToken = &token
		}
		session.Status = models.PhotoSessionCompleted
		session.CompletedAt = &now
		session.GalleryExpiresAt = &expiresAt
		session.ReportNumber = &number
		if roast != "" {
			searched := SearchedRoast(roast)
			session.Roast = &roast
			session.SearchedRoast = &searched
		}
		if damage != nil {
			stored := db.NewJSON(*damage)
			session.Damage = &stored
		}
		return session, model.Save(ctx, &session)
	})
}

// lockNumbering holds the event's numbering lock until the transaction ends: two kiosks of one event may finish at
// once, and each visit still gets its own number.
func lockNumbering(ctx context.Context, eventID int64) error {
	_, err := db.Exec(ctx, "select pg_advisory_xact_lock(7, ?)", eventID)
	return err
}

// nextReportNumber is the event's next visit number; the caller holds its numbering lock.
func nextReportNumber(ctx context.Context, eventID int64) (int, error) {
	last, err := model.Query[models.PhotoSession]().WhereEq("event_id", eventID).Max[*int](ctx, "report_number")
	if err != nil {
		return 0, err
	}
	if last == nil {
		return 1, nil
	}
	return *last + 1, nil
}

// catchUp gives a visit an older server completed during a deploy what it left out: a report number, the searched
// roast and the damage report the retry brings. A visit with all three is left unchanged.
func catchUp(ctx context.Context, session *models.PhotoSession, damage *models.Damage) error {
	changed := false
	if session.ReportNumber == nil {
		number, err := nextReportNumber(ctx, session.EventID)
		if err != nil {
			return err
		}
		session.ReportNumber, changed = &number, true
	}
	if session.Roast != nil && session.SearchedRoast == nil {
		searched := SearchedRoast(*session.Roast)
		session.SearchedRoast, changed = &searched, true
	}
	if session.Damage == nil && damage != nil {
		stored := db.NewJSON(*damage)
		session.Damage, changed = &stored, true
	}
	if !changed {
		return nil
	}

	return model.Save(ctx, session)
}

// NumberUnnumberedVisits numbers completed visits that have no report number, in the order they were completed. An
// older server still running during a deploy completes visits without one, and the gallery lists only numbered
// visits. Each event is numbered under its own numbering lock, so a visit completed meanwhile can't take a number
// twice.
func NumberUnnumberedVisits(ctx context.Context) error {
	events, err := model.Query[models.PhotoSession]().WhereEq("status", models.PhotoSessionCompleted).
		WhereNull("report_number").Distinct().OrderBy("event_id").Pluck[int64](ctx, "event_id")
	if err != nil {
		return err
	}
	for _, eventID := range events {
		if err := db.Transaction(ctx, func(ctx context.Context) error {
			if err := lockNumbering(ctx, eventID); err != nil {
				return err
			}
			_, err := db.Exec(ctx, `
				update photo_sessions s set report_number = numbered.number
				from (
					select id, (select coalesce(max(report_number), 0) from photo_sessions where event_id = ?)
						+ row_number() over (order by completed_at, id) as number
					from photo_sessions
					where event_id = ? and status = ? and report_number is null
				) numbered
				where s.id = numbered.id`, eventID, eventID, models.PhotoSessionCompleted)
			return err
		}); err != nil {
			return err
		}
	}

	return nil
}

// Gallery links are printed in QR codes, so they use APP_URL rather than the host the kiosk called.
func EventGalleryURL(ctx context.Context, event models.Event) string {
	return config.From(ctx).App.URL + "/gallery/" + event.Slug
}

func SessionGalleryURL(ctx context.Context, shareToken string) string {
	return config.From(ctx).App.URL + "/s/" + shareToken
}

// SharedPhotoSession finds the completed session behind a guest link that has not expired.
func SharedPhotoSession(ctx context.Context, shareToken string) (models.PhotoSession, error) {
	return model.Query[models.PhotoSession]().
		WhereEq("share_token", shareToken).
		// A deleted event's photos are gone for guests too.
		HasWhere("event", func(q *model.Builder[models.Event]) *model.Builder[models.Event] { return q.WhereNull("deleted_at") }).
		WhereEq("status", models.PhotoSessionCompleted).
		Where("gallery_expires_at", ">", date.Now(ctx).UTC()).First(ctx)
}

// SharedLinkLifetime is how long a photo link handed out under a session's gallery link may live: 15 minutes at
// most, and never past the gallery link itself.
func SharedLinkLifetime(ctx context.Context, session models.PhotoSession) time.Duration {
	return min(15*time.Minute, session.GalleryExpiresAt.Sub(date.Now(ctx).UTC()))
}

// ReportLabel is a report number as the receipt prints it, without the #: 7 is "0007".
func ReportLabel(number *int) *string {
	if number == nil {
		return nil
	}
	label := fmt.Sprintf("%04d", *number)

	return &label
}
