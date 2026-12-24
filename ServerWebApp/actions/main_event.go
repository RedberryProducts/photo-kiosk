package actions

import (
	"context"

	"go.laravel.com/db"
)

// ReplaceMainEvent unmarks the main event inside the caller's transaction, so the caller can mark another. Call it
// before locking any event: two admins choosing a main event at once then take turns instead of deadlocking.
func ReplaceMainEvent(ctx context.Context) error {
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(8, 0)"); err != nil {
		return err
	}

	_, err := db.Exec(ctx, "update events set is_main = false where is_main")
	return err
}
