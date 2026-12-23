package commands

import (
	"context"
	"errors"

	"go.laravel.com/queue"
	"go.laravel.com/schedule"

	"app/actions"
	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	// Selfies are deleted as they're searched; this catches any a search left behind.
	s.Call("sweep-selfies", func(ctx context.Context) error {
		_, err := actions.SweepSelfies(ctx)
		return err
	}).EveryFifteenMinutes().OnOneRunner()
	// A server still running the old code during a deploy completes visits without a number or a searched roast.
	s.Call("number-visits", actions.NumberUnnumberedVisits).EveryMinute().OnOneRunner()
	s.Call("fill-searched-roasts", actions.FillSearchedRoasts).EveryMinute().OnOneRunner()
	// Face data lives no longer than the photos guests can see.
	s.Call("forget-expired-faces", actions.ForgetExpiredFaces).Hourly().OnOneRunner()
	// Photos stored before recognition existed, or whose recognition failed every try, are queued again, up to three times.
	s.Call("recognize-missed-photos", recognizeMissedPhotos).EveryFifteenMinutes().OnOneRunner()
}

// missedPhotosPerRun keeps one run from flooding the queue: a backlog drains over a few runs.
const missedPhotosPerRun = 500

func recognizeMissedPhotos(ctx context.Context) error {
	ids, err := actions.TakeUnrecognizedPhotos(ctx, missedPhotosPerRun)
	if err != nil {
		return err
	}
	for i, id := range ids {
		if _, err := queue.Dispatch(ctx, jobs.RecognizeFaces{PhotoID: id}); err != nil {
			return errors.Join(err, actions.GiveBackRequeues(ctx, ids[i:]))
		}
	}

	return nil
}
