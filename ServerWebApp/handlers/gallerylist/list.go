// Package gallerylist reads and writes the state of a gallery list in its URL: the shot shown, the hour, the
// search, the page and the moment the list was opened. Back, Previous and Next restore a list from it.
package gallerylist

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// The two shots of a visit.
const (
	Breakdown = "breakdown" // the candid, first photo
	CoverUp   = "coverup"   // the posed, second photo
)

// maxPage keeps a typed page number from overflowing the offset; no party fills 10,000 pages.
const maxPage = 10_000

// queryLength is how much of a search the gallery reads.
const queryLength = 100

// Query is a search as the gallery reads it: trimmed, and cut to queryLength characters.
func Query(q string) string {
	q = strings.TrimSpace(q)
	if runes := []rune(q); len(runes) > queryLength {
		q = strings.TrimSpace(string(runes[:queryLength]))
	}
	return q
}

// List is a gallery list as its URL describes it.
type List struct {
	View  string
	Hour  *int
	Q     string
	Guest *int64
	// Until is when the list was opened, in Unix milliseconds: a visit completed even a moment later stays out.
	Until int64
	Page  int
}

// FromRequest reads the list from the query string, ignoring values that don't parse.
func FromRequest(r *web.Request) List {
	query := r.URL.Query()
	list := List{View: Breakdown, Q: Query(query.Get("q")), Page: 1}
	if len(actions.RoastWords(list.Q)) == 0 {
		// Words that are all too common ("the") or not words at all search for nothing, so they're no search.
		list.Q = ""
	}
	if query.Get("view") == CoverUp {
		list.View = CoverUp
	}
	if hour, err := strconv.Atoi(query.Get("hour")); err == nil && hour >= 0 && hour < 24 {
		list.Hour = &hour
	}
	if guest, err := strconv.ParseInt(query.Get("guest"), 10, 64); err == nil && guest > 0 {
		list.Guest = &guest
	}
	// The server sets until when a list opens, so one in the future is no list's and the list starts now.
	list.Until = date.Now(r).UnixMilli()
	if until, err := strconv.ParseInt(query.Get("until"), 10, 64); err == nil && until > 0 && until < list.Until {
		list.Until = until
	}
	if page, err := strconv.Atoi(query.Get("page")); err == nil && page > 1 && page <= maxPage {
		list.Page = page
	}

	return list
}

// ForEvent drops what the event doesn't allow: a list by guest needs face search on.
func (l List) ForEvent(event models.Event) List {
	if !event.FaceSearch {
		l.Guest = nil
	}
	return l
}

// Searching reports whether the list is a search's results rather than the whole gallery.
func (l List) Searching() bool {
	return l.Q != "" || l.Guest != nil
}

// Filter is the list's filter for an event.
func (l List) Filter(eventID int64) actions.VisitFilter {
	return actions.VisitFilter{
		EventID: eventID,
		Until:   time.UnixMilli(l.Until),
		Hour:    l.Hour,
		Words:   actions.SearchWords(l.Q),
		GuestID: l.Guest,
	}
}

// Whole is the whole gallery as of the same moment, with the same shot.
func (l List) Whole() List {
	return List{View: l.View, Until: l.Until, Page: 1}
}

func (l List) values() url.Values {
	values := url.Values{}
	if l.View == CoverUp {
		values.Set("view", CoverUp)
	}
	if l.Hour != nil {
		values.Set("hour", strconv.Itoa(*l.Hour))
	}
	if l.Q != "" {
		values.Set("q", l.Q)
	}
	if l.Guest != nil {
		values.Set("guest", strconv.FormatInt(*l.Guest, 10))
	}
	values.Set("until", strconv.FormatInt(l.Until, 10))

	return values
}

// GalleryURL is the list's page in an event's gallery.
func (l List) GalleryURL(slug string) string {
	values := l.values()
	if l.Page > 1 {
		values.Set("page", strconv.Itoa(l.Page))
	}

	return "/gallery/" + url.PathEscape(slug) + "?" + values.Encode()
}

// VisitURL opens a visit of the list, keeping the list for Back, Previous and Next.
func (l List) VisitURL(slug string, number int) string {
	return fmt.Sprintf("/gallery/%s/%d?%s", url.PathEscape(slug), number, l.values().Encode())
}

// OnPageOf is the list at the page holding the given place (1 is the first visit).
func (l List) OnPageOf(place int) List {
	l.Page = max(1, (place-1)/actions.VisitsPerPage+1)
	return l
}
