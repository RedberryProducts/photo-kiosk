package kiosks

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/sms"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type newKiosk struct {
	Name string `json:"name"`
}

func (f *newKiosk) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)))
}

func Index(r *web.Request) *web.Response {
	kiosks, err := model.Query[models.Kiosk]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	assignments, err := models.CurrentKioskAssignments(date.Now(r).UTC()).With("event").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Kiosks", inertia.Props{"kiosks": kiosks, "assignments": assignments})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[newKiosk]()
	if err != nil {
		return web.Fail(err)
	}

	token := models.NewKioskToken()
	kiosk := models.Kiosk{Name: form.Name, TokenHash: models.HashKioskToken(token)}
	if err := model.Create(r, &kiosk); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "kiosk_token", token)
	return web.RedirectRoute("admin.kiosks.index")
}

// maxPrintLimit keeps the value far inside the integer column.
const maxPrintLimit = 1_000_000

type printSettings struct {
	PrintLimit  *int      `json:"print_limit"`
	PrintWarnAt int       `json:"print_warn_at"`
	SMSPhones   []*string `json:"sms_phones"`
}

func (f *printSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PrintLimit, rule.Func(func(_ context.Context, field validation.Field) error {
			if f.PrintLimit != nil && (*f.PrintLimit < 1 || *f.PrintLimit > maxPrintLimit) {
				return field.Fail(fmt.Sprintf("The :attribute must be between 1 and %d.", maxPrintLimit))
			}
			return nil
		})),
		rule.Field(&f.PrintWarnAt, rule.Func(func(_ context.Context, field validation.Field) error {
			if f.PrintWarnAt < 0 || f.PrintWarnAt >= maxPrintLimit || (f.PrintLimit != nil && f.PrintWarnAt >= *f.PrintLimit) {
				return field.Fail("The :attribute must be zero or more, and below the print limit.")
			}
			return nil
		})),
		rule.Field(&f.SMSPhones, rule.Func(func(_ context.Context, field validation.Field) error {
			phones, err := normalizePhones(f.SMSPhones)
			switch {
			case err != nil:
				return field.Fail("Every number must start with + and the country code, such as +995 555 12 34 56.")
			case len(phones) > maxSMSPhones:
				return field.Fail(fmt.Sprintf("Add at most %d numbers.", maxSMSPhones))
			}
			return nil
		})),
	)
}

const maxSMSPhones = 5

// normalizePhones drops blank entries and repeats, and puts each number in E.164 form.
func normalizePhones(entries []*string) ([]string, error) {
	phones := []string{}
	for _, entry := range entries {
		if entry == nil || strings.TrimSpace(*entry) == "" {
			continue
		}
		phone, err := sms.Normalize(*entry)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(phones, phone) {
			phones = append(phones, phone)
		}
	}

	return phones, nil
}

// Update changes only the print settings, so a print landing at the same moment keeps its count.
func Update(r *web.Request) *web.Response {
	kiosk, err := model.Query[models.Kiosk]().FromRoute(r, "kiosk")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[printSettings]()
	if err != nil {
		return web.Fail(err)
	}

	phones, _ := normalizePhones(form.SMSPhones)
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Exec(ctx,
			"update kiosks set print_limit = ?, print_warn_at = ?, sms_phones = ?, updated_at = now() where id = ?",
			form.PrintLimit, form.PrintWarnAt, db.NewJSON(phones), kiosk.ID); err != nil {
			return err
		}
		// New settings that put the kiosk back above its warning point re-arm the warning for the next crossing.
		_, err := db.Exec(ctx, `
			update kiosks set low_paper_notified_at = null
			where id = ? and (print_limit is null or printed_count < print_limit - print_warn_at)`, kiosk.ID)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "kiosk_notice", fmt.Sprintf("Print settings saved for %s.", kiosk.Name))
	return web.RedirectRoute("admin.kiosks.index")
}
