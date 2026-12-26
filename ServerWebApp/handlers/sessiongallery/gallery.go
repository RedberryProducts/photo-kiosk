// Package sessiongallery serves the guest's private link to the photos of one booth visit.
package sessiongallery

import (
	"fmt"
	"maps"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/faces"
	"app/handlers/gallerylist"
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
	ReportNumber    *int             `json:"report_number"`
	EventName       string           `json:"event_name"`
	EventGalleryURL string           `json:"event_gallery_url"`
	Roast           *string          `json:"roast"`
	Damage          *models.Damage   `json:"damage"`
	Photos          []galleryPhoto   `json:"photos"`
	People          []actions.Person `json:"people"`
}

// Show keeps unknown and unfinished links indistinguishable.
func Show(r *web.Request) *web.Response {
	token := r.PathValue("share_token")
	session, err := actions.SharedPhotoSession(r, token)
	if db.IsNotFound(err) {
		return expiredFor(r, token)
	}
	if err != nil {
		return web.Fail(err)
	}

	return Render(r, session, gallerylist.FromRequest(r))
}

// Render shows a visit, from its QR link or from a list of the public gallery; Back, Previous and Next follow the list.
func Render(r *web.Request, session models.PhotoSession, list gallerylist.List) *web.Response {
	event, err := models.Events().WhereEq("id", session.EventID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	photos, err := model.Query[models.Photo]().WhereEq("photo_session_id", session.ID).OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Faces are only shown, and only lead anywhere, while the event has face search on.
	people := []actions.Person{}
	if event.FaceSearch {
		if people, err = actions.SessionPeople(r, session.ID); err != nil {
			return web.Fail(err)
		}
	}

	jsonResponse := r.ExpectsJSON()
	lifetime := actions.SharedLinkLifetime(r, session)
	response := gallery{
		SessionID:       session.ID,
		ReportNumber:    session.ReportNumber,
		EventName:       event.Name,
		EventGalleryURL: actions.EventGalleryURL(r, event),
		Roast:           session.Roast,
		Damage:          damageOf(session),
		Photos:          make([]galleryPhoto, 0, len(photos)),
		People:          people,
	}
	for _, photo := range photos {
		// The Inertia page uses same-origin photo routes. Only the JSON API needs signed storage URLs.
		var link string
		if jsonResponse {
			link, err = storage.TemporaryURL(r, photo.StoragePath, lifetime)
			if err != nil {
				return web.Fail(err)
			}
		}
		response.Photos = append(response.Photos, galleryPhoto{
			ID: photo.ID, Position: *photo.Position, URL: link, CapturedAt: photo.CapturedAt,
		})
	}

	if jsonResponse {
		return web.JSON(response)
	}

	navigation, err := navigate(r, event, session, list.ForEvent(event))
	if err != nil {
		return web.Fail(err)
	}
	props := galleryPageProps(*session.ShareToken, response)
	maps.Copy(props, navigation)
	props["faces"] = nil
	if event.FaceSearch {
		exclude := 0
		if session.ReportNumber != nil {
			exclude = *session.ReportNumber
		}
		base := "/gallery/" + event.Slug
		props["faces"] = map[string]any{
			"guestsUrl": base + "/guests", "selfieUrl": base + "/selfie-searches", "findUrl": base + "/find",
			"exclude": exclude, "recognizing": recognizing(r, photos),
		}
	}

	return inertia.Render("Gallery", props)
}

// recognizingFor is how long after its upload a photo's faces are worth waiting for: recognition takes seconds, so a
// photo still unrecognized after that failed, and waits for the recognize-missed-photos schedule instead.
const recognizingFor = 5 * time.Minute

// recognizing tells whether the visit's faces may still appear: a photo uploaded moments ago is still waiting for
// recognition, so the page checks again.
func recognizing(r *web.Request, photos []models.Photo) bool {
	if !faces.Available {
		return false
	}
	since := date.Now(r).UTC().Add(-recognizingFor)
	for _, photo := range photos {
		if photo.RecognizedAt == nil && photo.CreatedAt.After(since) {
			return true
		}
	}

	return false
}

// navigate places the visit in its list. A visit the list no longer holds, say after its hour or search changed,
// is placed in the whole gallery instead.
func navigate(r *web.Request, event models.Event, session models.PhotoSession, list gallerylist.List) (inertia.Props, error) {
	if list.Guest != nil {
		// A guest merged into another since the link was made is that other guest now.
		merged, ok, err := actions.MergedGuest(r, event.ID, *list.Guest)
		if err != nil {
			return nil, err
		}
		if ok {
			list.Guest = &merged
		}
	}
	neighbors, err := actions.VisitNeighbors(r, list.Filter(event.ID), session.ID)
	if err != nil {
		return nil, err
	}
	if neighbors.Place == 0 && (list.Searching() || list.Hour != nil) {
		list = list.Whole()
		if neighbors, err = actions.VisitNeighbors(r, list.Filter(event.ID), session.ID); err != nil {
			return nil, err
		}
	}

	link := func(number *int) any {
		if number == nil {
			return nil
		}
		return list.VisitURL(event.Slug, *number)
	}
	props := inertia.Props{
		"galleryUrl":     list.OnPageOf(neighbors.Place).GalleryURL(event.Slug),
		"fullGalleryUrl": nil,
		"previousUrl":    link(neighbors.Previous),
		"nextUrl":        link(neighbors.Next),
		// The guest a list of someone's visits is about, whose face the page then picks.
		"guest": list.Guest,
	}
	if list.Searching() {
		props["fullGalleryUrl"] = list.Whole().GalleryURL(event.Slug)
	}

	return props, nil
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

	report := sharedReport{Venue: session.EventName, Number: actions.ReportLabel(session.ReportNumber)}
	if len(session.Photos) > 0 {
		report.CapturedAt = &session.Photos[0].CapturedAt
	}

	return inertia.Props{
		"photos": photos,
		"people": session.People,
		"roast":  roastLines(session.Roast),
		"report": report,
		"damage": session.Damage,
	}
}

// damageOf is the visit's damage report, or nil for a visit from before kiosks sent it.
func damageOf(session models.PhotoSession) *models.Damage {
	if session.Damage == nil {
		return nil
	}

	return &session.Damage.V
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
