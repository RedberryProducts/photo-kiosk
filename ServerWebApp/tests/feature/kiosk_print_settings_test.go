package feature_test

import (
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/sms"
	"go.laravel.com/smstest"

	"app/models"
	"app/tests"
)

func kioskURL(kiosk models.Kiosk, action string) string {
	return fmt.Sprintf("/admin/kiosks/%d%s", kiosk.ID, action)
}

func TestAnAdminSetsPrintSettings(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Booth A", kioskToken)
	admin := createUser(client, true)
	panel := inertiaAdmin(t, client.NewBrowser().ActingAs(&admin))

	panel.PutJSON(kioskURL(kiosk, ""), map[string]any{
		"print_limit": 500, "print_warn_at": 25,
		"sms_phones": []string{"+995 555 12 34 56", "", "+995555000111", "+995-555-12-34-56"},
	}).AssertRedirect("/admin/kiosks").AssertFlash("kiosk_notice", "Print settings saved for Booth A.")

	saved := reloadKiosk(t, client, kiosk.ID)
	if *saved.PrintLimit != 500 || saved.PrintWarnAt != 25 {
		t.Errorf("limit %v, warn %d", saved.PrintLimit, saved.PrintWarnAt)
	}
	if got := saved.SMSPhones.V; !slices.Equal(got, []string{"+995555123456", "+995555000111"}) {
		t.Errorf("sms_phones = %v, want both numbers once, normalized, blanks dropped", got)
	}
}

func TestPrintSettingsAreValidated(t *testing.T) {
	for name, c := range map[string]struct {
		body  map[string]any
		field string
	}{
		"a zero limit":               {map[string]any{"print_limit": 0, "print_warn_at": 20}, "print_limit"},
		"a limit too big to store":   {map[string]any{"print_limit": 5000000000, "print_warn_at": 20}, "print_limit"},
		"a warning point at limit":   {map[string]any{"print_limit": 500, "print_warn_at": 500}, "print_warn_at"},
		"a negative warning point":   {map[string]any{"print_limit": 500, "print_warn_at": -1}, "print_warn_at"},
		"a number without + prefix":  {map[string]any{"print_limit": 500, "print_warn_at": 20, "sms_phones": []string{"+995555123456", "555123"}}, "sms_phones"},
		"a warning too big to store": {map[string]any{"print_limit": nil, "print_warn_at": 5_000_000_000}, "print_warn_at"},
		"too many numbers": {map[string]any{"print_limit": 500, "print_warn_at": 20, "sms_phones": []string{
			"+995555000001", "+995555000002", "+995555000003", "+995555000004", "+995555000005", "+995555000006"}}, "sms_phones"},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			kiosk := createKiosk(t, client, "Booth A", kioskToken)
			admin := createUser(client, true)

			inertiaAdmin(t, client.NewBrowser().ActingAs(&admin)).PutJSON(kioskURL(kiosk, ""), c.body).
				AssertUnprocessable().AssertInvalid(c.field)

			if saved := reloadKiosk(t, client, kiosk.ID); saved.PrintLimit != nil || len(saved.SMSPhones.V) != 0 {
				t.Errorf("a refused form changed the kiosk: %v %v", saved.PrintLimit, saved.SMSPhones.V)
			}
		})
	}
}

func TestPrintSettingsCanBeCleared(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Booth A", kioskToken)
	setPaper(t, client, kiosk.ID, 500, 20, []string{"+995555123456"}, 0)
	admin := createUser(client, true)

	inertiaAdmin(t, client.NewBrowser().ActingAs(&admin)).
		PutJSON(kioskURL(kiosk, ""), map[string]any{"print_limit": nil, "print_warn_at": 20, "sms_phones": []string{"", " "}}).
		AssertRedirect("/admin/kiosks")

	if saved := reloadKiosk(t, client, kiosk.ID); saved.PrintLimit != nil || len(saved.SMSPhones.V) != 0 {
		t.Errorf("limit %v, numbers %v: want both cleared", saved.PrintLimit, saved.SMSPhones.V)
	}
}

func TestPaperRefilledResetsTheCount(t *testing.T) {
	phone := "+995555123456"
	client, _, kiosk := kioskNearEmpty(t, []string{phone}, true)
	admin := createUser(client, true)

	inertiaAdmin(t, client.NewBrowser().ActingAs(&admin)).Post(kioskURL(kiosk, "/refill"), nil).
		AssertRedirect("/admin/kiosks").AssertFlash("kiosk_notice", "Paper count reset for Booth A.")

	client.AssertDatabaseHas("kiosks", db.Values{"id": kiosk.ID, "printed_count": 0, "low_paper_notified_at": nil})
}

func TestTheTestSMSLinkTextsTheKiosk(t *testing.T) {
	phone := "+995555123456"
	client, texts, kiosk := kioskNearEmpty(t, []string{phone}, false)
	admin := createUser(client, true)

	inertiaAdmin(t, client.NewBrowser().ActingAs(&admin)).Get(kioskURL(kiosk, "/test-sms")).
		AssertRedirect("/admin/kiosks").AssertFlash("kiosk_notice", "Test SMS sent to +995555123456.")

	want := `RDBR Photo Kiosk: test message for "Booth A". Low-paper alerts will come to this number.`
	texts.AssertSent(func(m sms.Message) bool { return m.To == phone && m.Text == want })
}

func TestTheTestSMSLinkTextsEveryNumber(t *testing.T) {
	client, texts, kiosk := kioskNearEmpty(t, []string{"+995555123456", "+995555000111"}, false)
	admin := createUser(client, true)

	inertiaAdmin(t, client.NewBrowser().ActingAs(&admin)).Get(kioskURL(kiosk, "/test-sms")).
		AssertRedirect("/admin/kiosks").AssertFlash("kiosk_notice", "Test SMS sent to +995555123456, +995555000111.")

	texts.AssertSentTimes(2)
}

func TestTheTestSMSLinkWithoutANumberSendsNothing(t *testing.T) {
	client, texts, kiosk := kioskNearEmpty(t, nil, false)
	admin := createUser(client, true)

	inertiaAdmin(t, client.NewBrowser().ActingAs(&admin)).Get(kioskURL(kiosk, "/test-sms")).
		AssertRedirect("/admin/kiosks").AssertFlash("kiosk_notice", "Booth A has no SMS number yet.")

	texts.AssertNothingSent()
}

func TestTheTestSMSLinkIsThrottled(t *testing.T) {
	phone := "+995555123456"
	client, texts, kiosk := kioskNearEmpty(t, []string{phone}, false)
	admin := createUser(client, true)
	panel := inertiaAdmin(t, client.NewBrowser().ActingAs(&admin))

	for range 3 {
		panel.Get(kioskURL(kiosk, "/test-sms")).AssertRedirect("/admin/kiosks")
	}
	panel.Get(kioskURL(kiosk, "/test-sms")).AssertTooManyRequests()

	texts.AssertSentTimes(3)
}

func TestOnlyAdminsChangePrintSettings(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)
	kiosk := createKiosk(t, client, "Booth A", kioskToken)
	setPaper(t, client, kiosk.ID, 500, 20, []string{"+995555123456"}, 480)
	member := createUser(client, false)
	settings := map[string]any{"print_limit": 1, "print_warn_at": 0, "sms_phones": []string{}}

	for name, browser := range map[string]*laraveltest.Client{
		"a stranger": client.NewBrowser(),
		"a member":   client.NewBrowser().ActingAs(&member),
	} {
		t.Run(name, func(t *testing.T) {
			put, post, get := browser.PutJSON(kioskURL(kiosk, ""), settings),
				browser.PostJSON(kioskURL(kiosk, "/refill"), nil),
				browser.Get(kioskURL(kiosk, "/test-sms"))
			if name == "a stranger" {
				put.AssertUnauthorized()
				post.AssertUnauthorized()
				get.AssertRedirect("/admin/login")
			} else {
				put.AssertForbidden()
				post.AssertForbidden()
				get.AssertForbidden()
			}
		})
	}

	client.AssertDatabaseHas("kiosks", db.Values{"id": kiosk.ID, "print_limit": 500, "printed_count": 480})
	texts.AssertNothingSent()
}

func TestANewKioskStartsWithTheDefaultWarningAndNoNumbers(t *testing.T) {
	client := tests.New(t)
	kiosk := createKiosk(t, client, "Booth A", kioskToken)

	saved := reloadKiosk(t, client, kiosk.ID)
	if saved.PrintWarnAt != models.DefaultPrintWarnAt {
		t.Errorf("print_warn_at = %d, want %d", saved.PrintWarnAt, models.DefaultPrintWarnAt)
	}
	phones, err := db.SelectOne[string](client.Context(), "select sms_phones::text from kiosks where id = ?", kiosk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if phones != "[]" {
		t.Errorf("sms_phones = %s, want []", phones)
	}
}

func TestSavingSettingsThatEndTheLowPaperStateReArmsTheWarning(t *testing.T) {
	phone := "+995555123456"
	client, _, kiosk := kioskNearEmpty(t, []string{phone}, true)
	admin := createUser(client, true)

	inertiaAdmin(t, client.NewBrowser().ActingAs(&admin)).
		PutJSON(kioskURL(kiosk, ""), map[string]any{"print_limit": 1000, "print_warn_at": 20, "sms_phones": []string{phone}}).
		AssertRedirect("/admin/kiosks")

	if reloadKiosk(t, client, kiosk.ID).LowPaperNotifiedAt != nil {
		t.Error("the warning stayed claimed, so reaching 980 of 1000 would send no SMS")
	}
}

func TestSavingSettingsWhilePaperIsStillLowKeepsTheWarning(t *testing.T) {
	phone := "+995555123456"
	client, _, kiosk := kioskNearEmpty(t, []string{phone}, true)
	admin := createUser(client, true)

	inertiaAdmin(t, client.NewBrowser().ActingAs(&admin)).
		PutJSON(kioskURL(kiosk, ""), map[string]any{"print_limit": 500, "print_warn_at": 20, "sms_phones": []string{phone, "+995555000111"}}).
		AssertRedirect("/admin/kiosks")

	if reloadKiosk(t, client, kiosk.ID).LowPaperNotifiedAt == nil {
		t.Error("the warning was re-armed, so the next print would text the same roll again")
	}
}
