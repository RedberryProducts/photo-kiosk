package models

import (
	"time"

	"go.laravel.com/model"
)

type KioskAssignment struct {
	model.Model

	ID         int64      `json:"id"`
	EventID    int64      `json:"event_id"`
	KioskID    int64      `json:"kiosk_id"`
	AssignedAt time.Time  `json:"assigned_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	DetachedAt *time.Time `json:"detached_at"`

	Kiosk *Kiosk `json:"kiosk,omitzero" model:"belongs_to"`
	Event *Event `json:"event,omitzero" model:"belongs_to"`
}

func OpenKioskAssignments() *model.Builder[KioskAssignment] {
	return model.Query[KioskAssignment]().WhereNull("detached_at")
}

func CurrentKioskAssignments(at time.Time) *model.Builder[KioskAssignment] {
	return OpenKioskAssignments().Where("expires_at", ">", at)
}
