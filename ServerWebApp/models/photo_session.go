package models

import (
	"time"
	"uuid"
)

// PhotoSessionSize is how many photos one booth visit takes. The photos_session_slot_check
// constraint repeats it.
const PhotoSessionSize = 2

const (
	PhotoSessionInProgress = "in_progress"
	PhotoSessionCompleted  = "completed"
)

type PhotoSession struct {
	ID               uuid.UUID  `json:"session_id"` // kiosk-generated, never assigned by the server
	KioskID          int64      `json:"-"`
	EventID          int64      `json:"-"`
	Status           string     `json:"status"`
	ShareToken       *string    `json:"-"`
	Roast            *string    `json:"-"`             // the caption the guest saw on the booth screen
	SearchedRoast    *string    `json:"-"`             // the roast's words as word search reads them (actions.SearchedRoast)
	ReportNumber     *int       `json:"report_number"` // printed on the receipt; one series per event
	GalleryExpiresAt *time.Time `json:"-"`
	CompletedAt      *time.Time `json:"-"`
	CreatedAt        time.Time  `json:"-"`
	UpdatedAt        time.Time  `json:"-"`
}
