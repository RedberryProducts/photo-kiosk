package feature_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/sms"
	"go.laravel.com/smstest"

	"app/jobs"
	"app/models"
	"app/tests"
)

// kioskNearEmpty is "Booth A": limit 500, 480 printed, so the warning point is passed.
func kioskNearEmpty(t *testing.T, phones []string, notified bool) (*laraveltest.Client, *smstest.Fake, models.Kiosk) {
	t.Helper()
	client := tests.New(t)
	texts := smstest.New(client)
	kiosk := createKiosk(t, client, "Booth A", kioskToken)
	if _, err := db.Exec(client.Context(),
		"update kiosks set print_limit = 500, sms_phones = ?, printed_count = 480, low_paper_notified_at = case when ? then now() end where id = ?",
		db.NewJSON(append([]string{}, phones...)), notified, kiosk.ID); err != nil {
		t.Fatal(err)
	}

	return client, texts, reloadKiosk(t, client, kiosk.ID)
}

// warningFor is the job RecordPrint queues for this phone and the kiosk's current warning.
func warningFor(kiosk models.Kiosk, phone string) jobs.LowPaperSMS {
	job := jobs.LowPaperSMS{KioskID: kiosk.ID, Phone: phone}
	if kiosk.LowPaperNotifiedAt != nil {
		job.WarnedAt = *kiosk.LowPaperNotifiedAt
	}

	return job
}

func reloadKiosk(t *testing.T, client *laraveltest.Client, id int64) models.Kiosk {
	t.Helper()
	kiosk, err := model.Find[models.Kiosk](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return kiosk
}

func TestTheLowPaperSMSTextsTheNumberItWasQueuedFor(t *testing.T) {
	phone := "+995555123456"
	client, texts, kiosk := kioskNearEmpty(t, []string{phone, "+995555000111"}, true)

	client.Attempt(warningFor(kiosk, phone)).AssertSucceeded()

	want := `RDBR Photo Kiosk: "Booth A" is low on paper — 480 of 500 printed. Refill it, then press "Paper refilled" in the admin panel.`
	texts.AssertSentTimes(1)
	texts.AssertSent(func(m sms.Message) bool { return m.To == phone && m.Text == want })
}

func TestTheLowPaperSMSIsSkippedAfterARefill(t *testing.T) {
	phone := "+995555123456"
	client, texts, kiosk := kioskNearEmpty(t, []string{phone}, false)

	client.Attempt(warningFor(kiosk, phone)).AssertSucceeded()

	texts.AssertNothingSent()
}

func TestTheLowPaperSMSIsSkippedForANumberRemovedSinceItWasQueued(t *testing.T) {
	client, texts, kiosk := kioskNearEmpty(t, []string{"+995555000111"}, true)

	client.Attempt(warningFor(kiosk, "+995555123456")).AssertSucceeded()

	texts.AssertNothingSent()
}

func TestTheLowPaperSMSIsSkippedWhenTheLimitWasRaisedSinceItWasQueued(t *testing.T) {
	phone := "+995555123456"
	client, texts, kiosk := kioskNearEmpty(t, []string{phone}, true)
	if _, err := db.Exec(client.Context(), "update kiosks set print_limit = 1000 where id = ?", kiosk.ID); err != nil {
		t.Fatal(err)
	}

	client.Attempt(warningFor(kiosk, phone)).AssertSucceeded()

	texts.AssertNothingSent()
}

func TestAnOldLowPaperSMSIsSkippedAfterTheWarningWasReArmed(t *testing.T) {
	phone := "+995555123456"
	client, texts, kiosk := kioskNearEmpty(t, []string{phone}, true)
	old := warningFor(kiosk, phone)
	old.WarnedAt = old.WarnedAt.Add(-time.Hour)

	client.Attempt(old).AssertSucceeded()

	texts.AssertNothingSent()
}

func TestAFailedLowPaperSMSKeepsTheWarningSoOtherNumbersAreNotTextedAgain(t *testing.T) {
	phone := "+995555123456"
	client, _, kiosk := kioskNearEmpty(t, []string{phone, "+995555000111"}, true)

	if err := (warningFor(kiosk, phone)).Failed(client.Context(), errors.New("provider down")); err != nil {
		t.Fatal(err)
	}

	if reloadKiosk(t, client, kiosk.ID).LowPaperNotifiedAt == nil {
		t.Error("the flag was cleared, so the next print would text the numbers that already got the message")
	}
}

func TestKioskPaperLow(t *testing.T) {
	limit := 500
	for _, c := range []struct {
		name    string
		limit   *int
		printed int
		want    bool
	}{
		{"no limit", nil, 9999, false},
		{"just before the warning point", &limit, 479, false},
		{"at the warning point", &limit, 480, true},
		{"past the limit", &limit, 600, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			k := models.Kiosk{PrintLimit: c.limit, PrintWarnAt: models.DefaultPrintWarnAt, PrintedCount: c.printed}
			if got := k.PaperLow(); got != c.want {
				t.Errorf("PaperLow() = %v, want %v", got, c.want)
			}
		})
	}
}
