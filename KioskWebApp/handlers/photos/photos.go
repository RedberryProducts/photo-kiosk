package photos

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/web"

	"app/cloud"
	"app/services"
)

type StorePhotos struct {
	A          *web.Upload `json:"a"`
	B          *web.Upload `json:"b"`
	AID        string      `json:"a_id"`
	BID        string      `json:"b_id"`
	CapturedAt time.Time   `json:"captured_at"`
}

// Store sends a turn's two photos to the server, which recognizes the guests in them.
func Store(r *web.Request) *web.Response {
	form, err := r.Bind[StorePhotos]()
	if err != nil {
		return web.Fail(err)
	}
	if form.A == nil || form.B == nil || !isUUID(form.AID) || !isUUID(form.BID) {
		return web.Abortf(http.StatusUnprocessableEntity, "Send both photos with their IDs.")
	}

	// Only the posed photo, taken after the countdown, counts on the leaderboard, so a turn counts once; it goes
	// first, so a server that fails halfway still has the photo that matters...
	for _, shot := range []struct {
		upload      *web.Upload
		id          string
		leaderboard bool
	}{{form.B, form.BID, true}, {form.A, form.AID, false}} {
		data, err := read(shot.upload)
		if err != nil {
			return web.Fail(err)
		}

		err = services.From(r).Cloud.Upload(r, cloud.Photo{
			ID:          shot.id,
			Data:        data,
			Name:        shot.upload.Name,
			CapturedAt:  form.CapturedAt,
			Leaderboard: shot.leaderboard,
		})
		if errors.Is(err, cloud.ErrNotConfigured) || errors.Is(err, cloud.ErrNoEvent) {
			return web.JSON(map[string]string{"message": "This kiosk has no server, or no event on now."}).WithStatus(http.StatusServiceUnavailable)
		}
		if err != nil && !shot.leaderboard {
			// The turn counted with its posed photo, so the booth still shows its leaderboard; only the gallery
			// misses the candid one...
			slog.WarnContext(r, "The booth couldn't upload a turn's candid photo.", "error", err)
		} else if err != nil {
			slog.WarnContext(r, "The booth couldn't upload a photo.", "error", err)

			return web.JSON(map[string]string{"message": "The server didn't take the photo."}).WithStatus(http.StatusBadGateway)
		}
	}

	return web.NoContent()
}

func read(upload *web.Upload) ([]byte, error) {
	file, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return io.ReadAll(file)
}

func isUUID(id string) bool {
	_, err := uuid.Parse(id)

	return err == nil
}
