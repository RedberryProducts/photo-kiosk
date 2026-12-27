package seeders

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/services"
)

// The local kiosk uses the same authentication and assignment checks as a physical kiosk.
func localKiosk(ctx context.Context) error {
	token := services.From(ctx).LocalKioskToken
	if config.From(ctx).App.Env != config.Local || token == "" {
		return nil
	}
	kiosk, _, err := model.FirstOrCreate[models.Kiosk](ctx, db.Values{"token_hash": models.HashKioskToken(token)}, db.Values{"name": "Local kiosk"})
	if err != nil {
		return err
	}
	if kiosk.DeletedAt != nil {
		return errors.New("local kiosk was deleted, generate a new LOCAL_KIOSK_TOKEN")
	}
	now := date.Now(ctx).UTC()
	assigned, err := models.CurrentKioskAssignments(now).WhereEq("kiosk_id", kiosk.ID).Exists(ctx)
	if err != nil || assigned {
		return err
	}

	const name = "Local test"
	slug, err := models.UniqueEventSlug(ctx, name)
	if err != nil {
		return err
	}
	event := models.Event{Name: name, Slug: slug, StartsAt: now, EndsAt: now.Add(72 * time.Hour)}
	if err := model.Create(ctx, &event); err != nil {
		return err
	}
	return actions.AssignKiosks(ctx, event, []int64{kiosk.ID})
}
