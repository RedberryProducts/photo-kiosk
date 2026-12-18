package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

type KioskAssigned struct {
	KioskID int64  `json:"kiosk_id"`
	EventID *int64 `json:"event_id"`
}

func (e KioskAssigned) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("kiosk.%d", e.KioskID))}
}

func (KioskAssigned) BroadcastAs() string {
	return "kiosk.assigned"
}
