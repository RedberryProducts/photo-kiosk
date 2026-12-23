package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGuestsAndPhotoFacesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "guests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("event_id").Index()
		table.JSONB("embeddings")
		table.Binary("thumbnail")
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "photo_faces", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("photo_id").Constrained().CascadeOnDelete()
		table.ForeignID("event_id")
		table.ForeignID("guest_id").Nullable().Constrained().NullOnDelete()
		table.JSONB("box")
		table.JSONB("embedding")
		table.Float("score")
		table.Float("similarity")
		table.String("quality")
		table.Timestamp("pending_until").Nullable()
		table.Timestamps()

		table.Index("event_id", "guest_id")
		// Recognition looks faces up by photo and by guest while it holds the event's lock.
		table.Index("photo_id")
		table.Index("guest_id")
	})
}
