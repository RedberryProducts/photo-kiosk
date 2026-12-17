package seeders

import (
	"context"

	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

func events(ctx context.Context) error {
	_, _, err := model.FirstOrCreate[models.Event](
		ctx,
		db.Values{"slug": "global"},
		db.Values{"name": "Global Event"},
	)

	return err
}
