package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPublicGalleryColumns numbers each event's visits, lets an event turn face search on, and keeps each photo's size
// so a face can be marked on any rendition of it.
func addPublicGalleryColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "photo_sessions", func(table *schema.Blueprint) {
		table.Integer("report_number").Nullable()
		table.Unique("event_id", "report_number")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "events", func(table *schema.Blueprint) {
		table.Boolean("face_search").Default(false)
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "photos", func(table *schema.Blueprint) {
		table.Integer("width").Nullable()
		table.Integer("height").Nullable()
	})
}
