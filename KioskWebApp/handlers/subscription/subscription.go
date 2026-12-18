package subscription

import (
	"net/http"
	"regexp"

	"go.laravel.com/httpclient"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
)

var activationChannel = regexp.MustCompile(`^private-kiosk\.\d+\.activation$`)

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

type grant struct {
	Auth string `json:"auth"`
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[form]()
	if err != nil {
		return web.Fail(err)
	}

	if !activationChannel.MatchString(input.ChannelName) {
		return web.Abort(http.StatusForbidden)
	}

	server := services.From(r).Server
	res, err := httpclient.Token(server.Token).JSON(input).Post(r, server.URL+"/api/v1/kiosk/subscription")
	if err != nil {
		return web.Fail(err)
	}
	if !res.Successful() {
		return web.Abort(res.Status)
	}

	signed, err := res.JSON[grant]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(signed)
}
