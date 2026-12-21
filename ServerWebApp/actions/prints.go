package actions

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/jobs"
)

// RecordPrint counts one printed receipt against the kiosk, once per photo session, and queues the
// low-paper SMS the first time the count reaches the kiosk's warning point. A repeated report counts nothing.
func RecordPrint(ctx context.Context, kioskID int64, sessionID uuid.UUID) (counted bool, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		marked, err := db.Exec(ctx, `
			update photo_sessions set printed_at = now()
			where id = ? and kiosk_id = ? and status = 'completed' and printed_at is null`, sessionID, kioskID)
		if err != nil {
			return err
		}
		if rows, _ := marked.RowsAffected(); rows == 0 {
			return nil
		}
		counted = true

		if _, err := db.Exec(ctx, "update kiosks set printed_count = printed_count + 1 where id = ?", kioskID); err != nil {
			return err
		}

		// Claiming the flag in one statement keeps two simultaneous prints from queueing two texts.
		claimed, err := db.Select[time.Time](ctx, `
			update kiosks set low_paper_notified_at = now()
			where id = ? and low_paper_notified_at is null and print_limit is not null and jsonb_array_length(sms_phones::jsonb) > 0
			and printed_count >= print_limit - print_warn_at
			returning low_paper_notified_at`, kioskID)
		if err != nil || len(claimed) == 0 {
			return err
		}
		phones, err := db.SelectOne[db.JSON[[]string]](ctx, "select sms_phones from kiosks where id = ?", kioskID)
		if err != nil {
			return err
		}
		for _, phone := range phones.V {
			if _, err := queue.Dispatch(ctx, jobs.LowPaperSMS{KioskID: kioskID, Phone: phone, WarnedAt: claimed[0]}); err != nil {
				return err
			}
		}

		return nil
	})

	return counted, err
}
