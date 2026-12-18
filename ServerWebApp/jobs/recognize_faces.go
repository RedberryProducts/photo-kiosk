package jobs

import (
	"context"

	"app/actions"
)

// RecognizeFaces credits the people in an uploaded photo to the event's guests.
type RecognizeFaces struct {
	PhotoID int64
}

func (j RecognizeFaces) Handle(ctx context.Context) error {
	return actions.RecognizeFaces(ctx, j.PhotoID)
}
