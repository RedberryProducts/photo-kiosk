package feature_test

import (
	"bytes"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/services"
	"app/tests"
)

func TestTheBoothPrintsAnApprovedReceipt(t *testing.T) {
	device := filepath.Join(t.TempDir(), "lp0")
	if err := os.WriteFile(device, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"PRINTER_DEVICE": device}))

	client.Upload("/api/printed-receipts", url.Values{}, webtest.FakeImage("receipt", "receipt.png", 576, 40)).
		AssertOK()

	job, err := os.ReadFile(device)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(job, []byte{0x1b, 0x40}) || !bytes.HasSuffix(job, []byte{0x1d, 0x56, 0x00}) {
		t.Fatalf("the printer got % x", job[:min(len(job), 16)])
	}
}

func TestTheBoothHearsWhenThePrinterIsMissing(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PRINTER_DEVICE": filepath.Join(t.TempDir(), "missing")}))

	client.Upload("/api/printed-receipts", url.Values{}, webtest.FakeImage("receipt", "receipt.png", 576, 40)).
		AssertStatus(http.StatusServiceUnavailable)
}

func TestTheBoothCantPrintAReceiptWiderThanThePaper(t *testing.T) {
	client := tests.New(t)

	client.Upload("/api/printed-receipts", url.Values{}, webtest.FakeImage("receipt", "receipt.png", 600, 40)).
		AssertStatus(http.StatusUnprocessableEntity)
}

func TestTheBoothCantPrintAReceiptLongerThanTheLimit(t *testing.T) {
	client := tests.New(t)

	client.Upload("/api/printed-receipts", url.Values{}, webtest.FakeImage("receipt", "receipt.png", 576, 4001)).
		AssertStatus(http.StatusUnprocessableEntity)
}

func TestDisabledPrintingNeverWritesToTheDevice(t *testing.T) {
	device := filepath.Join(t.TempDir(), "lp0")
	if err := os.WriteFile(device, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SERVER_URL": "https://server.test", "KIOSK_TOKEN": "test", "PRINTER_DEVICE": device,
	}))
	httpclienttest.New(client).Respond("server.test/api/v1/kiosk/me", httpclienttest.JSON(map[string]any{"printing_disabled": true}))
	client.Upload("/api/printed-receipts", url.Values{}, webtest.FakeImage("receipt", "receipt.png", 576, 40)).AssertStatus(http.StatusNoContent)
	if data, err := os.ReadFile(device); err != nil || len(data) != 0 {
		t.Fatalf("printer got %d bytes, err %v", len(data), err)
	}
}

func TestOfflinePrintingUsesLastKnownSetting(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		device := filepath.Join(t.TempDir(), "lp0")
		if err := os.WriteFile(device, nil, 0600); err != nil {
			t.Fatal(err)
		}
		client := tests.New(t, laraveltest.Env(map[string]string{
			"SERVER_URL": "https://server.test", "KIOSK_TOKEN": "kiosk-secret", "PRINTER_DEVICE": device,
		}))
		online := true
		httpclienttest.New(client).Respond("server.test/api/v1/kiosk/me", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			if online {
				return httpclienttest.JSON(map[string]bool{"printing_disabled": disabled})
			}
			return httpclienttest.FailedConnection()
		}))
		ctx := client.Context()
		if _, err := services.From(ctx).Cloud.Kiosk(ctx); err != nil {
			t.Fatal(err)
		}
		online = false
		response := client.Upload("/api/printed-receipts", url.Values{}, webtest.FakeImage("receipt", "receipt.png", 576, 40))
		if disabled {
			response.AssertStatus(http.StatusNoContent)
		} else {
			response.AssertOK()
		}
		data, err := os.ReadFile(device)
		if err != nil || (len(data) == 0) != disabled {
			t.Fatalf("printing disabled %v, wrote %d bytes: %v", disabled, len(data), err)
		}
	}
}
