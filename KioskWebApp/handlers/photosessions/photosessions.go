package photosessions

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/task"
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

	url, err := deliver(r, form)
	if err != nil {
		slog.WarnContext(r, "The booth shows no gallery link.", "error", err)

		return web.JSON(map[string]string{"message": "No gallery link this time."}).WithStatus(http.StatusServiceUnavailable)
	}

	return web.JSON(map[string]string{"url": url})
}

func deliver(r *web.Request, form StoreSession) (string, error) {
	ctx, cancel := context.WithTimeout(r, cloud.DeliveryTimeout)
	defer cancel()

	server := services.From(r).Cloud
	eventID, err := server.ActiveEvent(ctx)
	if err != nil {
		return "", err
	}
	if err := server.StartSession(ctx, form.SessionID, eventID); err != nil {
		return "", err
	}

	capturedAt := date.Now(r)
	err = task.Run(ctx,
		func(ctx context.Context) error {
			return server.UploadPhoto(ctx, form.SessionID, 1, form.PhotoA.Attachment(), capturedAt)
		},
		func(ctx context.Context) error {
			return server.UploadPhoto(ctx, form.SessionID, 2, form.PhotoB.Attachment(), capturedAt)
		},
	)
	if err != nil {
		return "", err
	}

	// Browsers send multipart text with CRLF line breaks; the stored roast keeps the booth's plain ones.
	return server.CompleteSession(ctx, form.SessionID, strings.ReplaceAll(form.Roast, "\r\n", "\n"))
}

// Print passes a print report on to the server. The booth keeps the report until this answers 2xx.
func Print(r *web.Request) *web.Response {
	session, err := uuid.Parse(r.PathValue("session"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	ctx, cancel := context.WithTimeout(r, cloud.DeliveryTimeout)
	defer cancel()
	if err := services.From(r).Cloud.ReportPrint(ctx, session); err != nil {
		slog.WarnContext(r, "The server did not take the print report.", "error", err)

		// A session the server refuses for good (another kiosk's, unknown or unfinished) must not stay queued forever.
		if refused, ok := errors.AsType[*httpclient.StatusError](err); ok &&
			(httpclient.PermanentStatus(refused.Response.Status) || refused.Response.Status == http.StatusConflict) {
			return web.JSON(map[string]string{"message": "The server will not count this print."}).WithStatus(http.StatusUnprocessableEntity)
		}

		return web.JSON(map[string]string{"message": "The print could not be reported."}).WithStatus(http.StatusServiceUnavailable)
	}

	return web.NoContent()
}
