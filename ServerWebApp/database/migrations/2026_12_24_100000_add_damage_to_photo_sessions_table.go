package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addDamageToPhotoSessionsTable keeps the rest of each visit's damage report, so its page shows the report the
// receipt printed. Visits from before have none, and their page shows no report.
func addDamageToPhotoSessionsTable(ctx context.Context) error {
	return schema.Alter(ctx, "photo_sessions", func(table *schema.Blueprint) {
		table.JSONB("damage").Nullable()
	})
}
