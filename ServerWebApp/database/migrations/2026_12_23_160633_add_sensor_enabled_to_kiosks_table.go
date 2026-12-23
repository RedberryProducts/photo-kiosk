package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSensorEnabledToKiosksTable(ctx context.Context) error {
	return schema.Alter(ctx, "kiosks", func(table *schema.Blueprint) {
		table.Boolean("sensor_enabled").Default(true)
	})
}
