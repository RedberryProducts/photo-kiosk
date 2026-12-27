package models

import (
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// PhotoSessionSize is how many photos one booth visit takes. The photos_session_slot_check
// constraint repeats it.
const PhotoSessionSize = 2

const (
	PhotoSessionInProgress = "in_progress"
	PhotoSessionCompleted  = "completed"
)

// Damage is the rest of the damage report the booth printed under the roast: what broke, its condition, the repair,
// the warranty and the bright side.
type Damage struct {
	ItemA      string `json:"item_a"`
	ItemB      string `json:"item_b"`
	Condition  string `json:"condition"`
	Repair     string `json:"repair"`
	Warranty   string `json:"warranty"`
	BrightSide string `json:"bright_side"`
}

type PhotoSession struct {
	model.Model

	ID               uuid.UUID        `json:"session_id"` // kiosk-generated, never assigned by the server
	KioskID          int64            `json:"-"`
	EventID          int64            `json:"-"`
	Status           string           `json:"status"`
	ShareToken       *string          `json:"-"`
	Roast            *string          `json:"-"`             // the caption the guest saw on the booth screen
	SearchedRoast    *string          `json:"-"`             // the roast's words as word search reads them (actions.SearchedRoast)
	Damage           *db.JSON[Damage] `json:"-"`             // nil for a visit from before kiosks sent it
	ReportNumber     *int             `json:"report_number"` // printed on the receipt; one series per event
	GalleryExpiresAt *time.Time       `json:"-"`
	CompletedAt      *time.Time       `json:"-"`
	CreatedAt        time.Time        `json:"-"`
	UpdatedAt        time.Time        `json:"-"`

	Event *Event `json:"event,omitzero" model:"belongs_to"`
}
