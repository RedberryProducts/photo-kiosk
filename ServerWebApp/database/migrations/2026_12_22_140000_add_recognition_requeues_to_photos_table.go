package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRecognitionRequeuesToPhotosTable(ctx context.Context) error {
	return schema.Alter(ctx, "photos", func(table *schema.Blueprint) {
		table.Integer("recognition_requeues").Default(0)
	})
}
