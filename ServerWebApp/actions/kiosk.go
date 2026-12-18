package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func AssignKiosk(ctx context.Context, kiosk *models.Kiosk, eventID *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, kiosk, db.Values{"event_id": eventID}); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.KioskAssigned{KioskID: kiosk.ID, EventID: kiosk.EventID})
	})
}
