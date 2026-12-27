package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	model.Model

	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	IsAdmin         bool       `json:"-" db:",default"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

type Users struct {
	auth.ModelUsers[User]
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereRaw("lower(email) = lower(?)", email).First(ctx)

	return auth.Found(&user, err)
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func AccessAdmin(_ context.Context, user *User) error {
	return auth.Allow(user.IsAdmin)
}

func DeleteAdmin(targetID int64) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID == targetID {
			return auth.Deny("You cannot delete your own account.")
		}
		return nil
	}
}
