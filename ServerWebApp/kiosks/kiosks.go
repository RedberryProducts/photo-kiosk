package kiosks

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

type Authenticated struct{}

func (Authenticated) Handle(r *web.Request, next web.Next) *web.Response {
	want := services.From(r).KioskToken
	got := r.BearerToken()

	if want == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		return web.Abort(http.StatusUnauthorized)
	}

	return next(r)
}
