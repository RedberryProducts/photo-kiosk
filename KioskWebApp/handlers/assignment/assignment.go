// Package assignment keeps the local browser informed without exposing the kiosk token.
package assignment

import (
	"time"

	"go.laravel.com/web"

	"app/services"
)

func Show(r *web.Request) *web.Response {
	client := services.From(r).Cloud
	return web.StreamEvents(func(send func(web.Event) error) error {
		// Scheduled starts and expirations have no admin action to broadcast.
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			changed := client.AssignmentChanges()
			assigned := client.Assigned(r)
			if r.Err() != nil {
				return nil
			}
			if err := send(web.Event{Name: "assignment", Data: assigned}); err != nil {
				return err
			}
			select {
			case <-r.Done():
				return nil
			case <-changed:
			case <-ticker.C:
			}
		}
	})
}
