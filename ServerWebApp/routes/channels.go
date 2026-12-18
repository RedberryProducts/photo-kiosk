package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("example-channel", func(_ *web.Request, _ *models.User) (bool, error) {
		return true, nil
	})

	channel.Private("kiosk.{kiosk}", func(_ *web.Request, user *models.User) (bool, error) {
		return user.IsAdmin, nil
	})
}
