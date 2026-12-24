package models

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
)

type Event struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	Slug     string    `json:"slug"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	// FaceSearch lets guests find their visits by selfie or by their face in a photo.
	FaceSearch bool `json:"face_search"`
	// IsMain is true for the one event whose gallery the landing page opens.
	IsMain    bool       `json:"is_main"`
	DeletedAt *time.Time `json:"-"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func Events() *model.Builder[Event] {
	return model.Query[Event]().WhereNull("deleted_at")
}

// UniqueEventSlug derives an ASCII slug from name that no event has used, deleted events included,
// so an old gallery link never starts pointing at a different event.
func UniqueEventSlug(ctx context.Context, name string) (string, error) {
	// str.Slug keeps non-Latin letters (and str.ASCII drops Georgian), so the result may be empty.
	base := str.Slug(str.ASCII(name))
	if len(base) > 150 {
		base = strings.TrimRight(base[:150], "-")
	}
	if base == "" {
		base = "event"
	}

	rows, err := db.Select[struct{ Slug string }](ctx,
		"select slug from events where slug = ? or slug like ?", base, base+"-%")
	if err != nil {
		return "", err
	}
	taken := make(map[string]bool, len(rows))
	for _, row := range rows {
		taken[row.Slug] = true
	}

	slug := base
	for n := 2; taken[slug]; n++ {
		slug = fmt.Sprintf("%s-%d", base, n)
	}
	return slug, nil
}
