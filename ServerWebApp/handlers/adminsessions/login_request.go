package adminsessions

import (
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, hash.Password),
	)
}
