package events

import (
	"go.laravel.com/broadcast"

	"app/handlers/kiosk"
)

type KioskAssigned struct {
	KioskID int64  `json:"kiosk_id"`
	EventID *int64 `json:"event_id"`
}

func (e KioskAssigned) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(kiosk.ActivationChannel(e.KioskID))}
}

func (KioskAssigned) BroadcastAs() string {
	return "kiosk.assigned"
}
