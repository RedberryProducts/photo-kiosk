package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPrintingDisabledToKiosksTable(ctx context.Context) error {
	return schema.Alter(ctx, "kiosks", func(table *schema.Blueprint) {
		table.Boolean("printing_disabled").Default(false)
	})
}
