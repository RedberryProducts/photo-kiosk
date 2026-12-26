package photosessions

import (
	"log/slog"
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/cloud"
	"app/services"
)

// The server refuses larger photos, so the relay rejects them before it starts a session there.
const maxPhotoKilobytes = 10 * 1024

type StoreSession struct {
	SessionID uuid.UUID   `json:"session_id"`
	PhotoA    *web.Upload `json:"photo_a"`
	PhotoB    *web.Upload `json:"photo_b"`
	Roast     string      `json:"roast"`
	// The rest of the damage report; the relay leaves it out when the booth's is incomplete.
	Damage *cloud.Damage `json:"damage"`
}

func (f *StoreSession) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SessionID, rule.Required),
		rule.Field(&f.PhotoA, rule.Required, rule.Max(maxPhotoKilobytes), rule.Mimes("image/jpeg", "image/png")),
		rule.Field(&f.PhotoB, rule.Required, rule.Max(maxPhotoKilobytes), rule.Mimes("image/jpeg", "image/png")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSession]()
	if err != nil {
		return web.Fail(err)
	}

	done, err := deliver(r, form)
	if err != nil {
		slog.WarnContext(r, "The booth shows no gallery link.", "error", err)

		return web.JSON(map[string]string{"message": "No gallery link this time.", "error": err.Error()}).
			WithStatus(http.StatusServiceUnavailable)
	}

	return web.JSON(map[string]any{"url": done.SessionGalleryURL, "number": done.ReportNumber, "printing_disabled": done.PrintingDisabled})
}

func deliver(r *web.Request, form StoreSession) (cloud.Completed, error) {
	a, err := form.PhotoA.Open()
	if err != nil {
		return cloud.Completed{}, err
	}
	defer a.Close()
	b, err := form.PhotoB.Open()
	if err != nil {
		return cloud.Completed{}, err
	}
	defer b.Close()
	return services.From(r).Photos.Submit(r, cloud.Visit{
		ID:         form.SessionID,
		CapturedAt: date.Now(r).UTC(),
		Types:      [2]string{form.PhotoA.ContentType(), form.PhotoB.ContentType()},
		Roast:      strings.ReplaceAll(form.Roast, "\r\n", "\n"),
		Damage:     form.Damage,
	}, a, b)
}
