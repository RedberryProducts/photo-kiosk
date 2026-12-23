package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addSearchedRoastToPhotoSessionsTable keeps each roast cleaned the way word search reads it, so a search doesn't
// clean every roast of the event again for every word. Earlier roasts are cleaned here by the SQL word search used
// before, which matches the same words; it keeps its own copy, so it cleans the same way whatever the app's code
// becomes.
func addSearchedRoastToPhotoSessionsTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "photo_sessions", func(table *schema.Blueprint) {
		table.Text("searched_roast").Nullable()
	}); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
		update photo_sessions set searched_roast = lower(regexp_replace(
			translate(regexp_replace(roast, '[''’]s\M', '', 'gi'), '''’', ''),
			'\m(about|all|an|and|being|did|for|from|got|had|her|him|his|how|it|its|just|like|me|more|my|one|or|our|she|some|something|that|the|them|they|this|to|was|we|were|when|with|you|youd|your|[[:alnum:]])\M',
			'', 'gi'))
		where roast is not null`)

	return err
}
