package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addEventForeignKeyToPhotosTable(ctx context.Context) error {
	return schema.Alter(ctx, "photos", func(table *schema.Blueprint) {
		table.Foreign("event_id").References("events", "id").RestrictOnDelete()
	})
}
