package models

import (
	"time"

	"go.laravel.com/model"
)

type Event struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	StartsAt  time.Time  `json:"starts_at"`
	EndsAt    time.Time  `json:"ends_at"`
	DeletedAt *time.Time `json:"-"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func Events() *model.Builder[Event] {
	return model.Query[Event]().WhereNull("deleted_at")
}
