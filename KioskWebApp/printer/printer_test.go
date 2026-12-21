package printer_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"testing"

	"app/printer"
)

func TestEncodeSendsTheImageAsRasterBandsThenCuts(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 300))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	img.Set(0, 0, color.Black)

	job, err := printer.Encode(img)
	if err != nil {
		t.Fatal(err)
	}

	first := []byte{0x1b, 0x40, 0x1d, 0x76, 0x30, 0x00, 2, 0, 0, 1, 0x80, 0x00}
	if !bytes.HasPrefix(job, first) {
		t.Fatalf("job starts with % x, want % x", job[:len(first)], first)
	}
	second := []byte{0x1d, 0x76, 0x30, 0x00, 2, 0, 44, 0}
	if !bytes.Contains(job, second) {
		t.Fatal("job has no second band of 44 rows")
	}
	if !bytes.HasSuffix(job, []byte{0x1b, 0x64, 0x04, 0x1d, 0x56, 0x42, 0x00}) {
		t.Fatal("job does not end with a feed and a cut")
	}
}

func TestTransparentPixelsPrintAsPaper(t *testing.T) {
	job, err := printer.Encode(image.NewRGBA(image.Rect(0, 0, 8, 1)))
	if err != nil {
		t.Fatal(err)
	}

	if job[10] != 0x00 {
		t.Fatalf("transparent row printed as % x", job[10])
	}
}

func TestEncodeRefusesAnImageWiderThanThePaper(t *testing.T) {
	_, err := printer.Encode(image.NewRGBA(image.Rect(0, 0, printer.Dots+1, 1)))

	if !errors.Is(err, printer.ErrTooWide) {
		t.Fatalf("err = %v, want ErrTooWide", err)
	}
}

func TestPrintSendsTheJobThroughARawQueue(t *testing.T) {
	bin := t.TempDir()
	got := filepath.Join(bin, "job")
	lp := "#!/bin/sh\necho \"$@\" > " + got + ".args\ncat > " + got + "\n"
	if err := os.WriteFile(filepath.Join(bin, "lp"), []byte(lp), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	if err := printer.New("", "zywell").Print(context.Background(), image.NewRGBA(image.Rect(0, 0, 8, 1))); err != nil {
		t.Fatal(err)
	}

	args, _ := os.ReadFile(got + ".args")
	if string(bytes.TrimSpace(args)) != "-d zywell -o raw" {
		t.Fatalf("lp got %q", args)
	}
	job, _ := os.ReadFile(got)
	if !bytes.HasPrefix(job, []byte{0x1b, 0x40}) {
		t.Fatalf("lp got % x", job)
	}
}

func TestEncodeRefusesAReceiptLongerThanTheLimit(t *testing.T) {
	_, err := printer.Encode(image.NewRGBA(image.Rect(0, 0, 8, printer.MaxRows+1)))

	if !errors.Is(err, printer.ErrTooLong) {
		t.Fatalf("err = %v, want ErrTooLong", err)
	}
}

func TestPrintSkipsAJobTheBoothGaveUpOn(t *testing.T) {
	device := filepath.Join(t.TempDir(), "lp0")
	if err := os.WriteFile(device, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := printer.New(device, "").Print(ctx, image.NewRGBA(image.Rect(0, 0, 8, 1)))

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if job, _ := os.ReadFile(device); len(job) != 0 {
		t.Fatalf("the printer got % x", job)
	}
}
