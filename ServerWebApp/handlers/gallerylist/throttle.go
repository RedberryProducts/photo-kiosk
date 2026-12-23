package gallerylist

import (
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// ThrottleSearches rate limits a gallery page that carries a word search, which scores every roast of the event;
// the plain list is left alone. Guests are counted by IP address, and a venue's Wi-Fi is one address for the whole
// party, so the limit matches the search dialog's.
type ThrottleSearches struct{}

func (ThrottleSearches) Handle(r *web.Request, next web.Next) *web.Response {
	if Query(r.URL.Query().Get("q")) == "" {
		return next(r)
	}

	return middleware.ThrottlePerMinute(300).WithBucket("gallery-search").Handle(r, next)
}
