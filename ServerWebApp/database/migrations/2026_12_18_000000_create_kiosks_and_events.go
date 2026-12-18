package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createKiosksTableIfMissing(ctx context.Context) error {
	// An earlier version of the admin-panel migration also created kiosks.
	exists, err := schema.HasTable(ctx, "kiosks")
	if err != nil || exists {
		return err
	}
	return createKiosksTable(ctx)
}

func createKiosksAndEvents(ctx context.Context) error {
	if err := schema.Create(ctx, "events", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(120)
		table.Timestamp("starts_at").Precision(6)
		table.Timestamp("ends_at").Precision(6)
		table.Timestamp("deleted_at").Precision(6).Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "kiosk_assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("event_id").Constrained()
		table.ForeignID("kiosk_id").Constrained()
		table.Timestamp("assigned_at").Precision(6)
		table.Timestamp("expires_at").Precision(6)
		table.Timestamp("detached_at").Precision(6).Nullable()
		table.Index("event_id")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, "create unique index kiosk_assignments_open_unique on kiosk_assignments (kiosk_id) where detached_at is null")
	return err
}
