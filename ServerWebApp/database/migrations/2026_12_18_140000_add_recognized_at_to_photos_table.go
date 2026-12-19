package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRecognizedAtToPhotosTable(ctx context.Context) error {
	return schema.Alter(ctx, "photos", func(table *schema.Blueprint) {
		table.Timestamp("recognized_at").Nullable()
	})
}
