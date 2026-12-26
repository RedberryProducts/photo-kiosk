package adminsessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
)

func Create(r *web.Request) *web.Response {
	if user := models.CurrentUser(r); user != nil && user.IsAdmin {
		return web.RedirectRoute("dashboard")
	}

	return inertia.Render("Admin/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[login]()
	if err != nil {
		return web.Fail(err)
	}

	emailRateKey := "admin-login:email:" + form.Email
	for _, attempt := range []struct {
		key   string
		limit rate.Limit
	}{
		{"admin-login:ip:" + r.IPNetwork(), rate.PerMinute(30)},
		{emailRateKey, rate.PerMinute(5)},
	} {
		if _, err := rate.Attempt(r, attempt.key, attempt.limit); err != nil {
			if throttled, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
				return web.Fail(throttled.On("credentials", "Too many sign-in attempts. Try again in :seconds seconds."))
			}

			return web.Fail(err)
		}
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil || !user.IsAdmin {
		return web.Invalid("credentials", "The email address or password is incorrect.")
	}
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	if err := rate.Clear(r, emailRateKey); err != nil {
		r.Report(err)
	}

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
