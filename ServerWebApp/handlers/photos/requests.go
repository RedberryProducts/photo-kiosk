package photos

import (
	"app/models"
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
		photoRules(&f.Photo),
		rule.Field(&f.ClientPhotoID, rule.Required, nonZeroUUID(&f.ClientPhotoID)),
		rule.Field(&f.EventID, rule.Required, rule.Min(1)),
		capturedAtRules(r, &f.CapturedAt),
	), nil
}

type StoreSessionPhoto struct {
	Photo          *web.Upload `json:"photo"`
	PhotoSessionID uuid.UUID   `json:"photo_session_id"`
	Position       int         `json:"position"`
	CapturedAt     time.Time   `json:"captured_at"`
}

func (f *StoreSessionPhoto) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		photoRules(&f.Photo),
		rule.Field(&f.PhotoSessionID, rule.Required, nonZeroUUID(&f.PhotoSessionID)),
		rule.Field(&f.Position, rule.Required, rule.Between(1, models.PhotoSessionSize)),
		capturedAtRules(r, &f.CapturedAt),
	), nil
}

func photoRules(photo **web.Upload) validation.FieldRules {
	return rule.Field(photo, rule.Required, rule.Max(10*1024), rule.Mimes("image/jpeg", "image/png"))
}

func capturedAtRules(r *web.Request, capturedAt *time.Time) validation.FieldRules {
	return rule.Field(capturedAt, rule.Required, rule.BeforeOrEqual(date.Now(r).Add(time.Minute))) // allow a 1 minute clock skew
}

func nonZeroUUID(id *uuid.UUID) rule.Func {
	return func(_ context.Context, field validation.Field) error {
		if *id == (uuid.UUID{}) {
			return field.Fail("The :attribute must be a non-zero UUID.")
		}
		return nil
	}
}
