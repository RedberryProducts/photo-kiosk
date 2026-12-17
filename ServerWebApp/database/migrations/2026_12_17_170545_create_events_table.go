package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "events", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Timestamps()
	})
}
