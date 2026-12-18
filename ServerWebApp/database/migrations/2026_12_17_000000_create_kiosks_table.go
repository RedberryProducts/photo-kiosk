package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createKiosksTable(ctx context.Context) error {
	return schema.Create(ctx, "kiosks", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("token_hash").Unique()
		//TODO No foreign key yet: the events table belongs to the admin panel work.
		table.BigInteger("event_id").Nullable()
		table.Timestamps()
	})
}
