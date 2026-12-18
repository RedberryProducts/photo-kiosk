package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/models"
)

func addPhotoSessions(ctx context.Context) error {
	if err := addEventSlugs(ctx); err != nil {
		return err
	}

	if err := schema.Create(ctx, "photo_sessions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("kiosk_id").Constrained()
		table.ForeignID("event_id").Constrained()
		table.String("status").Default(models.PhotoSessionInProgress)
		table.String("share_token").Nullable().Unique()
		table.Text("roast").Nullable()
		table.Timestamp("gallery_expires_at").Precision(6).Nullable()
		table.Timestamp("completed_at").Precision(6).Nullable()
		table.Timestamps()

		table.Check("photo_sessions_status_check", "status in ('in_progress', 'completed')")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "photos", func(table *schema.Blueprint) {
		table.ForeignUUID("photo_session_id").Nullable().Constrained()
		table.SmallInteger("position").Nullable()
		table.UUID("client_photo_id").Nullable().Change()

		table.Unique("photo_session_id", "position")
		table.Check("photos_session_slot_check", `
			(photo_session_id is null and position is null and client_photo_id is not null)
			or (photo_session_id is not null and position is not null and position between 1 and 2)
		`)
	})
}

func addEventSlugs(ctx context.Context) error {
	if err := schema.Alter(ctx, "events", func(table *schema.Blueprint) {
		table.String("slug").Length(160).Nullable()
	}); err != nil {
		return err
	}

	events, err := db.Select[struct {
		ID   int64
		Name string
	}](ctx, "select id, name from events order by id")
	if err != nil {
		return err
	}
	for _, event := range events {
		slug, err := models.UniqueEventSlug(ctx, event.Name)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "update events set slug = ? where id = ?", slug, event.ID); err != nil {
			return err
		}
	}

	return schema.Alter(ctx, "events", func(table *schema.Blueprint) {
		table.String("slug").Length(160).Change()
		table.Unique("slug")
	})
}
