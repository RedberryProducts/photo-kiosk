package migrations

import (
	"context"

	"app/actions"
)

// numberEarlierVisits numbers the visits completed before report numbers existed, so the gallery shows them too.
func numberEarlierVisits(ctx context.Context) error {
	return actions.NumberEarlierVisits(ctx)
}
