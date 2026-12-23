package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createGuestMergesTable remembers which guest each merged guest became, so a link to a merged guest still works.
func createGuestMergesTable(ctx context.Context) error {
	return schema.Create(ctx, "guest_merges", func(table *schema.Blueprint) {
		table.BigInteger("guest_id").Primary()
		table.ForeignID("merged_into").References("guests").CascadeOnDelete()
	})
}
