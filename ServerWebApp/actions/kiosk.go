package actions

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

var ErrInvalidEvent = errors.New("the event ID must be 1 or more")

func AssignKiosk(ctx context.Context, kiosk *models.Kiosk, eventID *int64) error {
	if eventID != nil && *eventID < 1 {
		return ErrInvalidEvent
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, kiosk, db.Values{"event_id": eventID}); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.KioskAssigned{KioskID: kiosk.ID, EventID: kiosk.EventID})
	})
}
