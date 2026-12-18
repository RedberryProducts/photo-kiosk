package adminusers

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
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
		return accountError(err)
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
		return accountError(err)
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

func administrators() *model.Builder[models.User] {
	return model.Query[models.User]().WhereEq("is_admin", true)
}

func accountError(err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", "The email has already been taken.")
	}
	return web.Fail(err)
}
