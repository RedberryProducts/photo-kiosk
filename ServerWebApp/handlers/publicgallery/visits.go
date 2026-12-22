package publicgallery

import (
	"go.laravel.com/date"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/gallerylist"
	"app/handlers/sessiongallery"
	"app/models"
)

// Show opens a visit by its report number, the public permalink a card or a search leads to.
func Show(r *web.Request) *web.Response {
	event, err := models.Events().FromRoute(r, "event")
	if err != nil {
		return web.Fail(err)
	}
	number, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	session, err := actions.VisitByNumber(r, event.ID, number)
	if err != nil {
		return web.Fail(err)
	}

	return sessiongallery.Render(r, session, gallerylist.FromRequest(r))
}

var reportNumber = regexp.MustCompile(`^#?\d{1,4}$`)

// What Find tells a guest whose search found nothing.
const (
	findEmpty       = "Enter a Damage Report number or a few words from the roast."
	findBadNumber   = "Check your Damage Report number."
	findNoNumber    = "No photos found. Check the number or scan your QR."
	findNoWords     = "Try a word from the roast or a Damage Report number."
	findNoRoast     = "No matching roasts. Try another word or a Damage Report number."
	findQueryLength = 100
)

// Find answers the search dialog with where to go: a number opens its visit, words open the matching visits.
// Anything that finds nothing answers 422 with what to tell the guest.
func Find(r *web.Request) *web.Response {
	event, err := models.Events().FromRoute(r, "event")
	if err != nil {
		return web.Fail(err)
	}
	text := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(text)) > findQueryLength {
		text = string([]rune(text)[:findQueryLength])
	}
	list := gallerylist.FromRequest(r).Whole()

	switch {
	case text == "":
		return nothing(findEmpty)
	case strings.HasPrefix(text, "#") || isDigits(text):
		number, _ := strconv.Atoi(strings.TrimPrefix(text, "#"))
		if !reportNumber.MatchString(text) || number == 0 {
			return nothing(findBadNumber)
		}
		if _, err := actions.VisitByNumber(r, event.ID, number); db.IsNotFound(err) {
			return nothing(findNoNumber)
		} else if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]string{"url": list.VisitURL(event.Slug, number)})
	}

	if len(actions.RoastWords(text)) == 0 {
		return nothing(findNoWords)
	}
	list.Q = text
	list.Until = date.Now(r).Unix()
	if _, total, err := actions.Visits(r, list.Filter(event.ID), 1); err != nil {
		return web.Fail(err)
	} else if total == 0 {
		return nothing(findNoRoast)
	}

	return web.JSON(map[string]string{"url": list.GalleryURL(event.Slug)})
}

func nothing(message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(http.StatusUnprocessableEntity)
}

func isDigits(s string) bool {
	return strings.Trim(s, "0123456789") == ""
}
