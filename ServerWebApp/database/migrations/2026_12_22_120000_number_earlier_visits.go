package migrations

import (
	"context"

	"go.laravel.com/db"
)

func numberEarlierVisits(ctx context.Context) error {
	return NumberEarlierVisits(ctx)
}

// NumberEarlierVisits gives every completed visit without a report number one, per event and in the order the
// visits were completed, after the numbers the event already has. Visits completed before numbering existed would
// otherwise never show in the gallery. It keeps its own SQL, so it numbers the same way whatever the app's code
// becomes.
func NumberEarlierVisits(ctx context.Context) error {
	// The same lock as completing a visit, so a visit completed meanwhile can't take a number twice.
	if _, err := db.Exec(ctx, `select pg_advisory_xact_lock(7, id::int) from events order by id`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
		update photo_sessions s set report_number = numbered.number
		from (
			select p.id, coalesce(top.number, 0) + row_number() over (partition by p.event_id order by p.completed_at, p.id) as number
			from photo_sessions p
			left join (
				select event_id, max(report_number) as number from photo_sessions group by event_id
			) top on top.event_id = p.event_id
			where p.status = 'completed' and p.report_number is null
		) numbered
		where s.id = numbered.id`)

	return err
}
