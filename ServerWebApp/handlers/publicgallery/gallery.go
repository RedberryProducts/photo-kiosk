// Package publicgallery is the party's public gallery: every completed visit as a card, with the shot, hour and
// page in the URL, and the search that finds a visit by its report number or its roast.
package publicgallery

import (
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/events"
	"app/handlers/gallerylist"
	"app/models"
)

// Card is a visit as a gallery card. The marks and CandidOnly describe the guest a list is filtered by.
type Card struct {
	Number     string            `json:"number"`
	Time       string            `json:"time"`
	URL        string            `json:"url"`
	Before     string            `json:"before"`
	After      string            `json:"after"`
	Roast      []string          `json:"roast"`
	MarkBefore *actions.FaceMark `json:"markBefore"`
	MarkAfter  *actions.FaceMark `json:"markAfter"`
	CandidOnly bool              `json:"candidOnly"`
}

// Cards makes the cards of a list's visits, each opening its visit within the list.
func Cards(list gallerylist.List, slug string, visits []actions.Visit) []Card {
	cards := make([]Card, 0, len(visits))
	for _, visit := range visits {
		photos := "/s/" + visit.ShareToken + "/photos/"
		cards = append(cards, Card{
			Number:     *actions.ReportLabel(&visit.ReportNumber),
			Time:       visit.LocalTime().Format("15:04"),
			URL:        list.VisitURL(slug, visit.ReportNumber),
			Before:     photos + "1?size=card",
			After:      photos + "2?size=card",
			Roast:      lines(visit.Roast),
			MarkBefore: visit.Mark(1),
			MarkAfter:  visit.Mark(2),
			CandidOnly: visit.CandidOnly,
		})
	}

	return cards
}

type eventInfo struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
	Date string `json:"date"`
	// Ended is true once the event is over: a gallery with nothing left to show has closed rather than waiting for
	// its first visit.
	Ended bool `json:"ended"`
}

type query struct {
	View  string `json:"view"`
	Hour  *int   `json:"hour"`
	Q     string `json:"q"`
	Guest *int64 `json:"guest"`
	Until int64  `json:"until"`
}

// Index shows a page of the gallery. A client asking for JSON gets the event's photos, as before the page existed.
func Index(r *web.Request) *web.Response {
	if r.ExpectsJSON() {
		return events.Show(r)
	}
	event, err := models.Events().FromRoute(r, "event")
	if err != nil {
		return web.Fail(err)
	}
	list := gallerylist.FromRequest(r).ForEvent(event)
	portrait := ""
	if list.Guest != nil {
		// A guest of another event, or none at all, is no search.
		if portrait, err = actions.GuestPortrait(r, event.ID, *list.Guest); err != nil {
			return web.Fail(err)
		}
		if portrait == "" {
			// A guest merged into another since the link was made is that other guest now.
			merged, ok, err := actions.MergedGuest(r, event.ID, *list.Guest)
			if err != nil {
				return web.Fail(err)
			}
			if ok {
				list.Guest = &merged
				return web.Redirect(list.GalleryURL(event.Slug))
			}
			list.Guest = nil
		}
	}
	if list.Q == "" && r.URL.Query().Has("q") {
		return web.Redirect(list.GalleryURL(event.Slug))
	}
	if list.Guest == nil && r.URL.Query().Has("guest") {
		// A guest the gallery doesn't list (any more) opens the whole gallery, at its own address.
		return web.Redirect(list.GalleryURL(event.Slug))
	}
	filter := list.Filter(event.ID)

	hours, err := actions.VisitHours(r, filter)
	if err != nil {
		return web.Fail(err)
	}
	if list.Hour != nil && !slices.Contains(hours, *list.Hour) {
		// A saved link to an hour whose visits have since expired opens the whole night.
		list.Hour = nil
		list.Page = 1
		return web.Redirect(list.GalleryURL(event.Slug))
	}
	visits, total, err := actions.Visits(r, filter, list.Page)
	if err != nil {
		return web.Fail(err)
	}
	pages := max(1, (total+actions.VisitsPerPage-1)/actions.VisitsPerPage)
	if list.Page > pages {
		// A saved link to a page that visits expiring have since emptied opens the last page there is.
		list.Page = pages
		return web.Redirect(list.GalleryURL(event.Slug))
	}
	return inertia.Render("PublicGallery", inertia.Props{
		"event":  eventInfo{Name: event.Name, Slug: event.Slug, Date: event.StartsAt.In(actions.GalleryLocation).Format("02.01.2006"), Ended: date.Now(r).After(event.EndsAt)},
		"query":  query{View: list.View, Hour: list.Hour, Q: list.Q, Guest: list.Guest, Until: list.Until},
		"visits": Cards(list, event.Slug, visits),
		"hours":  hours,
		"page":   list.Page,
		"pages":  pages,
		"total":  total,
		"search": searchOf(list, portrait),
		"links":  links(event, list),
	})
}

// searchOf describes the search a list shows, if any: the words, or the guest whose visits these are.
func searchOf(list gallerylist.List, portrait string) any {
	if list.Guest != nil {
		return map[string]any{"kind": "face", "guest": *list.Guest, "portrait": portrait}
	}
	if list.Q != "" {
		return map[string]any{"kind": "words", "q": list.Q}
	}

	return nil
}

func links(event models.Event, list gallerylist.List) map[string]any {
	base := "/gallery/" + event.Slug
	selfie := any(nil)
	if event.FaceSearch {
		selfie = base + "/selfie-searches"
	}

	return map[string]any{
		"base":   base,
		"find":   base + "/find",
		"selfie": selfie,
		"clear":  list.Whole().GalleryURL(event.Slug),
	}
}

func lines(roast *string) []string {
	out := []string{}
	if roast == nil {
		return out
	}
	for line := range strings.Lines(*roast) {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}

	return out
}
