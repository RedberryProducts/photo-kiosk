package adminpanel

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Protect(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.AccessAdmin); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	inertia.Share(r, "admin", map[string]string{"name": user.Name, "email": user.Email})
	inertia.EncryptHistory(r)

	return next(r).WithHeader("Cache-Control", "private, no-store")
}
