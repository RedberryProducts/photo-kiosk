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
	img.Set(15, 24, color.Black)

	job, err := printer.Encode(img)
	if err != nil {
		t.Fatal(err)
	}

	first := []byte{0x1b, 0x40, 0x1d, 0x76, 0x30, 0x00, 1, 0, 24, 0, 0x80, 0x00}
	if !bytes.HasPrefix(job, first) {
		t.Fatalf("job starts with % x, want % x", job[:len(first)], first)
	}
	if bands := bytes.Count(job, []byte{0x1d, 0x76, 0x30, 0x00}); bands != 13 {
		t.Fatalf("job has %d bands, want 13", bands)
	}
	if !bytes.Contains(job, []byte{0x1d, 0x76, 0x30, 0x00, 2, 0, 24, 0, 0x00, 0x01}) {
		t.Fatal("the second band is not cut to its last black dot")
	}
	last := []byte{0x1d, 0x76, 0x30, 0x00, 1, 0, 12, 0}
	if !bytes.Contains(job, last) {
		t.Fatal("job has no last band of 12 rows")
	}
	if !bytes.HasSuffix(job, []byte{0x1b, 0x64, 8, 0x1d, 0x56, 0x00}) {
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

func TestPrintWritesTheWholeJobToTheDevice(t *testing.T) {
	device := filepath.Join(t.TempDir(), "lp0")
	if err := os.WriteFile(device, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, printer.Dots, 100))
	want, err := printer.Encode(img)
	if err != nil {
		t.Fatal(err)
	}

	p := printer.New(device, "")
	p.JobFile = filepath.Join(t.TempDir(), "job.bin")
	if err := p.Print(context.Background(), img); err != nil {
		t.Fatal(err)
	}
	if saved, _ := os.ReadFile(p.JobFile); !bytes.Equal(saved, want) {
		t.Fatalf("the saved job has %d bytes, want %d", len(saved), len(want))
	}

	if got, _ := os.ReadFile(device); !bytes.Equal(got, want) {
		t.Fatalf("the printer got %d bytes, want the %d-byte job", len(got), len(want))
	}
}

// Reads the job back the way the printer does: every band starts at the left edge and is as wide as it says.
func TestTrimmedBandsPrintEveryDot(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, printer.Dots, 100))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(178, 30, 398, 80), image.Black, image.Point{}, draw.Src)
	img.Set(printer.Dots-1, 99, color.Black)

	job, err := printer.Encode(img)
	if err != nil {
		t.Fatal(err)
	}

	rest, y := job[2:], 0
	for bytes.HasPrefix(rest, []byte{0x1d, 0x76, 0x30, 0x00}) {
		width, rows := int(rest[4])|int(rest[5])<<8, int(rest[6])|int(rest[7])<<8
		rest = rest[8:]
		for range rows {
			for x := range printer.Dots {
				black := x/8 < width && rest[x/8]&(0x80>>(x%8)) != 0
				if want := img.RGBAAt(x, y).R == 0; black != want {
					t.Fatalf("dot %d,%d black = %t, want %t", x, y, black, want)
				}
			}
			rest = rest[width:]
			y++
		}
	}
	if y != 100 {
		t.Fatalf("the job has %d rows, want 100", y)
	}
	if full := 100 * printer.Dots / 8; len(job) >= full {
		t.Fatalf("the job has %d bytes, no less than the untrimmed %d", len(job), full)
	}
}
