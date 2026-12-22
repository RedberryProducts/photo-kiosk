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
func StartPhotoSession(ctx context.Context, id uuid.UUID, kioskID, eventID int64) (models.PhotoSession, bool, error) {
	now := date.Now(ctx).UTC()
	inserted, err := db.Table("photo_sessions").InsertOrIgnore(ctx, db.Values{
		"id": id, "kiosk_id": kioskID, "event_id": eventID, "status": models.PhotoSessionInProgress,
		"created_at": now, "updated_at": now,
	})
	if err != nil {
		return models.PhotoSession{}, false, err
	}

	session, err := model.Find[models.PhotoSession](ctx, id)
	return session, inserted == 1, err
}

const sessionGalleryLifetime = 30 * 24 * time.Hour

var ErrPhotoSessionIncomplete = errors.New("photo session is missing photos")

// CompletePhotoSession closes the session once every slot holds a photo and keeps the roast the
// guest saw. Completing it again returns it unchanged, so a retry gets the same links and roast.
func CompletePhotoSession(ctx context.Context, id uuid.UUID, roast string) (models.PhotoSession, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.PhotoSession, error) {
		session, err := model.Query[models.PhotoSession]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil || session.Status == models.PhotoSessionCompleted {
			return session, err
		}

		photos, err := model.Query[models.Photo]().WhereEq("photo_session_id", id).Count(ctx)
		if err != nil {
			return session, err
		}
		if photos < models.PhotoSessionSize {
			return session, ErrPhotoSessionIncomplete
		}

		// Two kiosks of one event may finish at once; each visit still gets its own number.
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(7, ?)", session.EventID); err != nil {
			return session, err
		}
		number, err := db.SelectOne[int](ctx, `
			select coalesce(max(report_number), 0) + 1 from photo_sessions where event_id = ?`, session.EventID)
		if err != nil {
			return session, err
		}

		now := date.Now(ctx).UTC()
		expiresAt := now.Add(sessionGalleryLifetime)
		token := rand.Text()
		session.Status = models.PhotoSessionCompleted
		session.CompletedAt = &now
		session.GalleryExpiresAt = &expiresAt
		session.ShareToken = &token
		session.ReportNumber = &number
		if roast != "" {
			session.Roast = &roast
		}
		return session, model.Save(ctx, &session)
	})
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
		WhereRaw("exists (select 1 from events e where e.id = event_id and e.deleted_at is null)").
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

// NumberEarlierVisits gives every completed visit without a report number one, per event and in the order the
// visits were completed, after the numbers the event already has. Visits completed before numbering existed would
// otherwise never show in the gallery, and completing them again keeps them as they are.
func NumberEarlierVisits(ctx context.Context) error {
	// The same lock as CompletePhotoSession, so a visit completed meanwhile can't take a number twice.
	if _, err := db.Exec(ctx, `select pg_advisory_xact_lock(7, id::int) from events order by id`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
		update photo_sessions s set report_number = numbered.number
		from (
			select p.id, coalesce(top.number, 0) + row_number() over (partition by p.event_id order by p.completed_at, p.id) as number
			from photo_sessions p
			left join (
				select event_id, max(report_number) as number from photo_sessions group by event_id
			) top on top.event_id = p.event_id
			where p.status = ? and p.report_number is null
		) numbered
		where s.id = numbered.id`, models.PhotoSessionCompleted)

	return err
}
