package adminusers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	users, err := administrators().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Users/Index", inertia.Props{"users": users})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Admin/Users/Editor")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.AdminAccount]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CreateAdmin(r, form); err != nil {
		return accountError(r, err)
	}

	inertia.Flash(r, "user_notice", "User created.")
	return web.RedirectRoute("admin.users.index")
}

func Edit(r *web.Request) *web.Response {
	user, err := administrators().FromRoute(r, "user")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Users/Editor", inertia.Props{
		"user": user, "can_delete": user.ID != models.CurrentUser(r).ID,
	})
}

func Update(r *web.Request) *web.Response {
	attempt, err := r.Bind[currentPasswordAttempt]()
	if err != nil {
		return web.Fail(err)
	}
	// Count attempts before the transaction, so a failed check cannot roll back a hit in the database cache.
	actorKey := fmt.Sprintf("admin-credentials:user:%d", models.CurrentUser(r).ID)
	if attempt.CurrentPassword != "" {
		if response := throttleCredentialChange(r, actorKey); response != nil {
			return response
		}
	}

	var passwordChanged bool
	user, err := db.TransactionValue(r, func(ctx context.Context) (models.User, error) {
		request := r.WithContext(ctx)
		user, err := administrators().LockForUpdate().FromRoute(request, "user")
		if err != nil {
			return user, err
		}

		form := actions.AdminAccountFor(user)
		if err := request.ValidateInto(&form); err != nil {
			return user, err
		}

		user.Name = form.Name
		if !strings.EqualFold(user.Email, form.Email) {
			user.EmailVerifiedAt = nil
		}
		user.Email = form.Email
		passwordChanged = form.Password != ""
		if passwordChanged {
			user.Password, err = hash.Make(ctx, form.Password)
			if err != nil {
				return user, err
			}
		}

		if err := model.Save(ctx, &user); err != nil {
			return user, err
		}
		return user, nil
	})
	if err != nil {
		return accountError(r, err)
	}

	if attempt.CurrentPassword != "" {
		if err := rate.Clear(r, actorKey); err != nil {
			r.Report(err)
		}
	}
	if passwordChanged && user.ID == models.CurrentUser(r).ID {
		if err := auth.Login(r, &user, false); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "user_notice", "User updated.")
	return web.RedirectRoute("admin.users.index")
}

func Destroy(r *web.Request) *web.Response {
	userID, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteAdmin(userID)); err != nil {
		return web.Fail(err)
	}

	adminID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		// Lock both accounts in the same order so concurrent deletes cannot remove both admins.
		users, err := administrators().WhereIn("id", []int64{adminID, userID}).OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(users) != 2 {
			return &web.Error{Status: http.StatusNotFound}
		}

		_, err = administrators().WhereEq("id", userID).Delete(ctx)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "user_notice", "User deleted.")
	return web.RedirectRoute("admin.users.index")
}

type currentPasswordAttempt struct {
	CurrentPassword string `json:"current_password"`
}

func throttleCredentialChange(r *web.Request, actorKey string) *web.Response {
	for _, attempt := range []struct {
		key   string
		limit rate.Limit
	}{
		{"admin-credentials:ip:" + r.IPNetwork(), rate.PerMinute(30)},
		{actorKey, rate.PerMinute(5)},
	} {
		if _, err := rate.Attempt(r, attempt.key, attempt.limit); err != nil {
			if throttled, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
				return web.Fail(throttled.On("current_password", "Too many attempts. Try again in :seconds seconds."))
			}
			return web.Fail(err)
		}
	}
	return nil
}

func administrators() *model.Builder[models.User] {
	return model.Query[models.User]().WhereEq("is_admin", true)
}

func accountError(r *web.Request, err error) *web.Response {
	if db.IsUniqueViolation(err) {
		slog.WarnContext(r, "Could not save the administrator account.", "error", err)
		return web.Invalid("email", "The email has already been taken.")
	}
	return web.Fail(err)
}
