package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPhotosTable(ctx context.Context) error {
	return schema.Create(ctx, "photos", func(table *schema.Blueprint) {
		table.ID()

		table.ForeignID("event_id")
		table.ForeignID("kiosk_id")

		table.UUID("client_photo_id")
		table.String("storage_path")
		table.String("share_token").Unique()
		table.String("mime_type")
		table.BigInteger("size_bytes")

		table.Timestamp("captured_at")
		table.Timestamps()

		table.Unique("kiosk_id", "client_photo_id")
		table.Index("event_id", "captured_at")
	})
}
