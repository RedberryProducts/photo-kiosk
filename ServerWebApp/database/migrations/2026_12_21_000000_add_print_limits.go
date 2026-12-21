package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/models"
)

func addPrintLimits(ctx context.Context) error {
	if err := schema.Alter(ctx, "kiosks", func(table *schema.Blueprint) {
		table.Integer("print_limit").Nullable()
		table.Integer("print_warn_at").Default(models.DefaultPrintWarnAt)
		table.String("sms_phone").Length(32).Nullable()
		table.Integer("printed_count").Default(0)
		table.Timestamp("low_paper_notified_at").Precision(6).Nullable()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "photo_sessions", func(table *schema.Blueprint) {
		table.Timestamp("printed_at").Precision(6).Nullable()
	})
}
