package actions

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type AdminAccount struct {
	Name                 string `json:"name"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	CurrentPassword      string `json:"current_password"`
	userID               int64
	userEmail            string
}

func AdminAccountFor(user models.User) AdminAccount {
	return AdminAccount{userID: user.ID, userEmail: user.Email}
}

func (f *AdminAccount) Rules() validation.Rules {
	uniqueEmail := model.Unique[models.User]().IgnoreCase()
	if f.userID != 0 {
		uniqueEmail = uniqueEmail.Ignore(f.userID)
	}
	needsPassword := f.userID == 0 || f.Password != "" || f.PasswordConfirmation != ""
	needsCurrentPassword := f.userID != 0 && (needsPassword || !strings.EqualFold(f.Email, f.userEmail))

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), uniqueEmail),
		rule.Field(&f.Password, rule.When(needsPassword, rule.Required, rule.Min(15), hash.Password, rule.Confirmed)),
		rule.Field(&f.CurrentPassword, rule.When(needsCurrentPassword, rule.Required, auth.CurrentPassword)),
	)
}

func CreateAdmin(ctx context.Context, account AdminAccount) error {
	hashed, err := hash.Make(ctx, account.Password)
	if err != nil {
		return err
	}

	user := models.User{Name: account.Name, Email: account.Email, Password: hashed, IsAdmin: true}
	return model.Create(ctx, &user)
}
