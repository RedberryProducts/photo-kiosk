package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

type Photo struct {
	model.Model

	ID                  int64      `json:"id"`
	EventID             int64      `json:"event_id"`
	KioskID             int64      `json:"kiosk_id"`
	ClientPhotoID       *uuid.UUID `json:"client_photo_id"`
	PhotoSessionID      *uuid.UUID `json:"photo_session_id"`
	Position            *int16     `json:"position"`
	StoragePath         string     `json:"-"`
	ShareToken          string     `json:"-"`
	MimeType            string     `json:"mime_type"`
	SizeBytes           int64      `json:"size_bytes"`
	CapturedAt          time.Time  `json:"captured_at"`
	RecognizedAt        *time.Time `json:"recognized_at"`
	RecognitionRequeues int        `json:"-"`
	// Width and Height are learned when the photo's faces are looked for.
	Width  *int `json:"width"`
	Height *int `json:"height"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Event *Event `json:"event,omitzero" model:"belongs_to"`
}
