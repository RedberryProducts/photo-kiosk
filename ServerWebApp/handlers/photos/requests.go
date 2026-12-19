package photos

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StorePhoto struct {
	Photo         *web.Upload `json:"photo"`
	ClientPhotoID uuid.UUID   `json:"client_photo_id"`
	EventID       int64       `json:"event_id"`
	CapturedAt    time.Time   `json:"captured_at"`
	// Leaderboard false keeps the photo off the leaderboard: its faces aren't recognized.
	Leaderboard *bool `json:"leaderboard"`
}

func (f *StorePhoto) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Photo, rule.Required, rule.Max(10*1024), rule.Mimes("image/jpeg", "image/png")),
		rule.Field(&f.ClientPhotoID, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if f.ClientPhotoID == (uuid.UUID{}) {
				return field.Fail("The :attribute must be a non-zero UUID.")
			}
			return nil
		})),
		rule.Field(&f.EventID, rule.Required, rule.Min(1)),
		rule.Field(&f.CapturedAt, rule.Required, rule.BeforeOrEqual(date.Now(r).Add(time.Minute))), // allow a 1 minute clock skew
	), nil
}
