// Package subscription signs a kiosk's subscription to its own channel.
package subscription

import (
	"net/http"

	"go.laravel.com/broadcast"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/kiosk"
)

type form struct {
	SocketID    string `json:"socket_id"`
	ChannelName string `json:"channel_name"`
}

func (f *form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SocketID, rule.Required),
		rule.Field(&f.ChannelName, rule.Required),
	)
}

// Store stands in for POST /broadcasting/auth, which sits behind CSRF and a browser session.
// A kiosk may only ever get a grant for its own channels.
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[form]()
	if err != nil {
		return web.Fail(err)
	}

	id := kiosk.Current(r).ID
	var channel string
	switch input.ChannelName {
	case "private-" + kiosk.Channel(id):
		channel = kiosk.Channel(id)
	case "private-" + kiosk.ActivationChannel(id):
		channel = kiosk.ActivationChannel(id)
	default:
		return web.Abort(http.StatusForbidden)
	}
	if err := broadcast.ValidateSocket(input.SocketID); err != nil {
		return web.Fail(err)
	}

	grant, err := broadcast.From(r).Authorize(input.SocketID, broadcast.Private(channel), nil)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(grant)
}
