package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ReplaceMainEvent unmarks the main event inside the caller's transaction, so the caller can mark another. Call it
// before locking any event: two admins choosing a main event at once then take turns instead of deadlocking.
func ReplaceMainEvent(ctx context.Context) error {
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(8, 0)"); err != nil {
		return err
	}

	_, err := model.Query[models.Event]().WhereEq("is_main", true).Update(ctx, db.Values{"is_main": false, "updated_at": db.Raw("updated_at")})
	return err
}
