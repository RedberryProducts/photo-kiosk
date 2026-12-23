package feature_test

import (
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHomePageDisplaysEventsOrderedByStartTime(t *testing.T) {
	client := tests.New(t)
	now := client.Now().Truncate(time.Second)
	event := client.Create(factories.Event, func(e *models.Event) {
		e.StartsAt = now
	})
	otherEvent := client.Create(factories.Event, func(e *models.Event) {
		e.StartsAt = now.Add(-time.Hour)
	})

	client.Get("/").AssertOK().AssertInertia("Events/Index").
		AssertProp("events.0.id", event.ID).
		AssertProp("events.1.id", otherEvent.ID).
		AssertProp("events.0.starts_at", event.StartsAt).
		AssertProp("events.0.slug", event.Slug)
}

func TestHomePageExcludesDeletedEvents(t *testing.T) {
	client := tests.New(t)
	now := client.Now().Truncate(time.Second)
	event := client.Create(factories.Event)
	client.Create(factories.Event, func(e *models.Event) {
		deletedAt := now.Add(-time.Hour)
		e.DeletedAt = &deletedAt
	})

	client.Get("/").AssertOK().AssertInertia("Events/Index").
		AssertProp("events.0.id", event.ID).
		AssertPropMissing("events.1")
}

func TestHomePageDisplaysEmptyEventList(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Events/Index").AssertProp("events", []models.Event{})
}
