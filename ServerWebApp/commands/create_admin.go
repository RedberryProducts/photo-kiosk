package commands

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
)

type CreateAdmin struct{}

func (*CreateAdmin) Name() string        { return "admin:create" }
func (*CreateAdmin) Description() string { return "Create an administrator account" }

func (*CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "Admin name", console.Required())
	if err != nil {
		return err
	}
	email, err := c.Ask(ctx, "Admin email address", console.Required())
	if err != nil {
		return err
	}
	password, err := c.Secret(ctx, "Admin password (at least 15 characters)",
		console.Required(), console.Hint("Leading and trailing whitespace is removed."))
	if err != nil {
		return err
	}
	confirmation, err := c.Secret(ctx, "Confirm admin password", console.Required())
	if err != nil {
		return err
	}

	account := adminAccount{
		Name:                 strings.TrimSpace(name),
		Email:                strings.ToLower(strings.TrimSpace(email)),
		Password:             password,
		PasswordConfirmation: confirmation,
	}
	invalid, err := validation.Validate(ctx, &account)
	if err != nil {
		return err
	}
	if len(invalid) > 0 {
		return errors.New(invalid[0].Messages[0])
	}

	hashed, err := hash.Make(ctx, account.Password)
	if err != nil {
		return err
	}
	user := models.User{Name: account.Name, Email: account.Email, Password: hashed, IsAdmin: true}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	c.Success("Administrator account created.")

	return nil
}
