package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

// RecognizeFaces credits the people in an uploaded photo to the event's guests.
type RecognizeFaces struct {
	PhotoID int64
}

// JobOptions tries a recognition again after a passing failure, such as the
// database or storage stumbling; a photo already recognized is skipped.
func (RecognizeFaces) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
	}
}

func (j RecognizeFaces) Handle(ctx context.Context) error {
	return actions.RecognizeFaces(ctx, j.PhotoID)
}
