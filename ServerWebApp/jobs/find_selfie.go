package jobs

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/queue"

	"app/actions"
)

// FindSelfie looks for a guest's photos with the selfie they uploaded.
type FindSelfie struct {
	SearchID uuid.UUID
}

// JobOptions runs a search once: the guest is waiting on the page, and the
// selfie is deleted when the search fails rather than kept for a retry.
func (FindSelfie) JobOptions() queue.Options {
	return queue.Options{Tries: 1}
}

func (j FindSelfie) Handle(ctx context.Context) error {
	if err := actions.FindSelfie(ctx, j.SearchID); err != nil {
		return errors.Join(err, actions.FailSelfieSearch(ctx, j.SearchID))
	}

	return nil
}
