package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDeletedAtToKiosksTable(ctx context.Context) error {
	return schema.Alter(ctx, "kiosks", func(table *schema.Blueprint) {
		table.Timestamp("deleted_at").Precision(6).Nullable()
	})
}
