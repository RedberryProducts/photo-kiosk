package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheKioskScreenRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Kiosk")
}

func TestTheKioskFlowPreviewRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/flow").AssertOK().AssertInertia("KioskFlow")
}

func TestTheReceiptPreviewRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/receipt").AssertOK().AssertInertia("ReceiptPreview")
}

func TestThePrintedReceiptPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/receipt/print").AssertOK().AssertInertia("PrintedReceipt")
}
