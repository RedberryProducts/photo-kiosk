package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addIsMainToEventsTable marks the event whose gallery the landing page opens. Only one event can be it.
func addIsMainToEventsTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "events", func(table *schema.Blueprint) {
		table.Boolean("is_main").Default(false)
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, "create unique index events_main_unique on events (is_main) where is_main")
	return err
}
