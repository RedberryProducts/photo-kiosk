package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/sms"

	"app/models"
)

// LowPaperSMS tells whoever looks after a kiosk that its printer is about to run out of paper.
type LowPaperSMS struct {
	KioskID int64
	Phone   string
	// WarnedAt is the warning this text belongs to; a re-armed kiosk has a newer one.
	WarnedAt time.Time
}

func (j LowPaperSMS) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{30 * time.Second, 2 * time.Minute}}
}

// Handle sends nothing when, since the job was queued, the paper was refilled, the warning was re-armed,
// the number was removed, or the limit was cleared or raised so the paper is no longer low.
func (j LowPaperSMS) Handle(ctx context.Context) error {
	kiosk, err := model.Find[models.Kiosk](ctx, j.KioskID)
	if err != nil {
		return err
	}
	if kiosk.LowPaperNotifiedAt == nil || !kiosk.LowPaperNotifiedAt.Equal(j.WarnedAt) || !kiosk.PaperLow() || !slices.Contains(kiosk.SMSPhones.V, j.Phone) {
		return nil
	}

	return sms.To(j.Phone).Send(ctx, LowPaperText(kiosk))
}

// Failed only logs: clearing the warning would text the numbers that already got it on the next print.
func (j LowPaperSMS) Failed(ctx context.Context, err error) error {
	slog.ErrorContext(ctx, "The low-paper SMS could not be sent.", "kiosk_id", j.KioskID, "phone", j.Phone, "error", err)

	return nil
}

func LowPaperText(k models.Kiosk) string {
	return fmt.Sprintf(`RDBR Photo Kiosk: "%s" is low on paper — %d of %d printed. Refill it, then press "Paper refilled" in the admin panel.`,
		k.Name, k.PrintedCount, *k.PrintLimit)
}

// TestText is what the admin panel's "Send test SMS" link sends.
func TestText(k models.Kiosk) string {
	return fmt.Sprintf(`RDBR Photo Kiosk: test message for "%s". Low-paper alerts will come to this number.`, k.Name)
}
