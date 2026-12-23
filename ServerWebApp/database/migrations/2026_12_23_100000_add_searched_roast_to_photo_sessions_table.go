package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSearchedRoastToPhotoSessionsTable keeps each roast cleaned the way word search reads it, so a search doesn't
// clean every roast of the event again for every word. The roasts already there are cleaned by the
// fill-searched-roasts schedule, with the same code as new ones, so old and new roasts are searched alike.
func addSearchedRoastToPhotoSessionsTable(ctx context.Context) error {
	return schema.Alter(ctx, "photo_sessions", func(table *schema.Blueprint) {
		table.Text("searched_roast").Nullable()
	})
}
