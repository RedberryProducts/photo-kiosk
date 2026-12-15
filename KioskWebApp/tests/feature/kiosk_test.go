package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheKioskPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Kiosk").
		AssertProp("party.tagline", "PARTY · DEC 24 · 21:00 · ZECHE").
		AssertProp("party.photoCaption", "my big break · zeche · 24.12.26")
}

func TestTheKioskPageIsTitledAfterTheBooth(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertTitle("Big Break Booth")
}
