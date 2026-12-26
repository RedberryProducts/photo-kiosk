package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Guest is a person recognized in an event's photos.
type Guest struct {
	model.Model

	ID         int64                `json:"id"`
	EventID    int64                `json:"event_id"`
	Embeddings db.JSON[[][]float32] `json:"-"`
	Thumbnail  []byte               `json:"-"`
	Faces      []PhotoFace          `json:"faces,omitzero" model:"has_many"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GuestMerge keeps an old guest link working after two guests are combined.
type GuestMerge struct {
	model.Model

	ID         int64 `db:"guest_id" json:"guest_id"`
	MergedInto int64 `json:"merged_into"`
}

// PhotoFace is one face found in a photo. GuestID is nil while nobody is
// sure who it is; such a face waits for its guest until PendingUntil.
type PhotoFace struct {
	model.Model

	ID           int64              `json:"id"`
	PhotoID      int64              `json:"photo_id"`
	EventID      int64              `json:"event_id"`
	GuestID      *int64             `json:"guest_id"`
	Box          db.JSON[[4]int]    `json:"box"`
	Embedding    db.JSON[[]float32] `json:"-"`
	Score        float64            `json:"score"`
	Similarity   float64            `json:"similarity"`
	Quality      string             `json:"quality"`
	PendingUntil *time.Time         `json:"pending_until"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
