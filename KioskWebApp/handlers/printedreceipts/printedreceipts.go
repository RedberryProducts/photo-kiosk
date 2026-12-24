package printedreceipts

import (
	"context"
	"errors"
	"image/png"
	"io"
	"log/slog"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/printer"
	"app/services"
)

type StoreReceipt struct {
	Receipt *web.Upload `json:"receipt"`
}

func (f *StoreReceipt) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Receipt, rule.Required, rule.Max(5*1024), rule.Mimes("image/png")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreReceipt]()
	if err != nil {
		return web.Fail(err)
	}

	file, err := form.Receipt.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()

	size, err := png.DecodeConfig(file)
	if err != nil {
		slog.WarnContext(r, "Could not decode the receipt image.", "error", err)
		return message("The receipt image can't be read.", http.StatusUnprocessableEntity)
	}
	if err := printer.Fits(size.Width, size.Height); err != nil {
		slog.WarnContext(r, "The receipt does not fit the paper.", "width", size.Width, "height", size.Height, "error", err)
		return message("The receipt doesn't fit the paper.", http.StatusUnprocessableEntity)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return web.Fail(err)
	}

	img, err := png.Decode(file)
	if err != nil {
		slog.WarnContext(r, "Could not decode the receipt image.", "error", err)
		return message("The receipt image can't be read.", http.StatusUnprocessableEntity)
	}

	svc := services.From(r)
	// Recheck at print time for stale screens and direct requests. Standalone booths have no admin server.
	if svc.Server.URL != "" || svc.Server.Token != "" {
		kiosk, err := svc.Cloud.Kiosk(r)
		if err != nil {
			slog.WarnContext(r, "Skipping paper receipt because printing settings are unavailable.", "error", err)
			return web.NoContent()
		}
		if kiosk.PrintingDisabled {
			return web.NoContent()
		}
	}
	if err := svc.Printer.Print(r, img); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			slog.InfoContext(r, "The booth gave up on the receipt before it printed.", "error", err)

			return message("Too late to print.", http.StatusRequestTimeout)
		}
		slog.WarnContext(r, "The receipt didn't print.", "error", err)

		return web.JSON(map[string]string{"message": "The printer isn't reachable.", "error": err.Error()}).
			WithStatus(http.StatusServiceUnavailable)
	}

	return web.JSON(map[string]string{"message": "Printed."})
}

func message(text string, status int) *web.Response {
	return web.JSON(map[string]string{"message": text}).WithStatus(status)
}
