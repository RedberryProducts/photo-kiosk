// Package sessiongallery serves the guest's private link to the photos of one booth visit.
package sessiongallery

import (
	"fmt"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type galleryPhoto struct {
	ID         int64     `json:"id"`
	Position   int16     `json:"position"`
	URL        string    `json:"url"`
	CapturedAt time.Time `json:"captured_at"`
}

type gallery struct {
	SessionID       uuid.UUID        `json:"session_id"`
	EventName       string           `json:"event_name"`
	EventGalleryURL string           `json:"event_gallery_url"`
	Roast           *string          `json:"roast"`
	Photos          []galleryPhoto   `json:"photos"`
	People          []actions.Person `json:"people"`
}

// Show answers 404 for unknown, unfinished and expired links alike, so a token's existence never leaks.
func Show(r *web.Request) *web.Response {
	session, err := actions.SharedPhotoSession(r, r.PathValue("share_token"))
	if err != nil {
		return web.Fail(err)
	}
	event, err := models.Events().WhereEq("id", session.EventID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	photos, err := model.Query[models.Photo]().WhereEq("photo_session_id", session.ID).OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	people, err := actions.SessionPeople(r, session.ID)
	if err != nil {
		return web.Fail(err)
	}

	lifetime := actions.SharedLinkLifetime(r, session)
	response := gallery{
		SessionID:       session.ID,
		EventName:       event.Name,
		EventGalleryURL: actions.EventGalleryURL(r, event),
		Roast:           session.Roast,
		Photos:          make([]galleryPhoto, 0, len(photos)),
		People:          people,
	}
	for _, photo := range photos {
		link, err := storage.TemporaryURL(r, photo.StoragePath, lifetime)
		if err != nil {
			return web.Fail(err)
		}
		response.Photos = append(response.Photos, galleryPhoto{
			ID: photo.ID, Position: *photo.Position, URL: link, CapturedAt: photo.CapturedAt,
		})
	}

	if r.ExpectsJSON() {
		return web.JSON(response)
	}

	return inertia.Render("Gallery", galleryPageProps(r.PathValue("share_token"), response))
}

type sharedPhoto struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
}

type sharedReport struct {
	Number     *string    `json:"number"`
	Venue      string     `json:"venue"`
	CapturedAt *time.Time `json:"captured_at"`
}

var photoFilenames = map[int16]string{1: "before.jpg", 2: "after.jpg"}

func galleryPageProps(shareToken string, session gallery) inertia.Props {
	photos := make([]sharedPhoto, 0, len(session.Photos))
	for _, photo := range session.Photos {
		photos = append(photos, sharedPhoto{
			URL:      fmt.Sprintf("/s/%s/photos/%d", shareToken, photo.Position),
			Filename: photoFilenames[photo.Position],
		})
	}

	report := sharedReport{Venue: session.EventName}
	if len(session.Photos) > 0 {
		report.CapturedAt = &session.Photos[0].CapturedAt
	}

	gallery := "/s/" + shareToken

	return inertia.Props{
		"photos": photos,
		"people": session.People,
		"findYourself": map[string]string{
			"guestsUrl": gallery + "/guests",
			"selfieUrl": gallery + "/selfie-searches",
		},
		"roast":       roastLines(session.Roast),
		"report":      report,
		"damage":      nil,
		"galleryUrl":  nil,
		"previousUrl": nil,
		"nextUrl":     nil,
	}
}

func roastLines(roast *string) []string {
	lines := []string{}
	if roast == nil {
		return lines
	}
	for line := range strings.Lines(*roast) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}

	return lines
}
