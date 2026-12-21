// Package printer sends receipts to the booth's USB thermal printer as ESC/POS raster images.
package printer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"os"
	"os/exec"
)

// Dots is the printable width of 80 mm paper at 203 dpi.
const Dots = 576

// Some printers drop rows from one large raster command, so the image goes out in bands.
const bandRows = 256

// MaxRows bounds a receipt to about 50 cm of paper; the booth's receipt is under 2,000 rows.
const MaxRows = 4000

var (
	ErrTooWide = fmt.Errorf("printer: receipts are at most %d dots wide", Dots)
	ErrTooLong = fmt.Errorf("printer: receipts are at most %d rows long", MaxRows)
)

// Fits checks a receipt's size before it is decoded, so a small file can't expand into a huge image.
func Fits(width, height int) error {
	if width > Dots {
		return ErrTooWide
	}
	if height > MaxRows {
		return ErrTooLong
	}
	return nil
}

// Printer writes to the device file on the kiosk (Linux usblp). Queue, when set, sends the job through
// a raw CUPS queue instead, which is how a Mac reaches a USB receipt printer.
type Printer struct {
	Device string
	Queue  string
}

func New(device, queue string) *Printer {
	return &Printer{Device: device, Queue: queue}
}

// Print skips a job whose context has ended: the booth has already given up on it, and paper that comes
// out later would land in the next guest's session.
func (p *Printer) Print(ctx context.Context, img image.Image) error {
	job, err := Encode(img)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.Queue != "" {
		lp := exec.CommandContext(ctx, "lp", "-d", p.Queue, "-o", "raw")
		lp.Stdin = bytes.NewReader(job)
		if out, err := lp.CombinedOutput(); err != nil {
			return fmt.Errorf("printer: lp -d %s: %w: %s", p.Queue, err, bytes.TrimSpace(out))
		}
		return nil
	}
	if p.Device == "" {
		return errors.New("printer: PRINTER_DEVICE is not set")
	}

	device, err := os.OpenFile(p.Device, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("printer: open %s: %w", p.Device, err)
	}
	if _, err := device.Write(job); err != nil {
		device.Close()
		return fmt.Errorf("printer: write %s: %w", p.Device, err)
	}

	return device.Close()
}

// Encode builds the whole print job: reset, the dithered image, a short feed and a partial cut.
func Encode(img image.Image) ([]byte, error) {
	bounds := img.Bounds()
	if err := Fits(bounds.Dx(), bounds.Dy()); err != nil {
		return nil, err
	}

	rows := dither(img)
	widthBytes := (bounds.Dx() + 7) / 8

	var job bytes.Buffer
	job.Write([]byte{0x1b, 0x40})
	for top := 0; top < len(rows); top += bandRows {
		band := rows[top:min(top+bandRows, len(rows))]
		job.Write([]byte{0x1d, 0x76, 0x30, 0x00, byte(widthBytes), byte(widthBytes >> 8), byte(len(band)), byte(len(band) >> 8)})
		for _, row := range band {
			job.Write(row)
		}
	}
	job.Write([]byte{0x1b, 0x64, 0x04})
	job.Write([]byte{0x1d, 0x56, 0x42, 0x00})

	return job.Bytes(), nil
}

// dither turns the image into packed 1-bit rows (set bit = black dot). Floyd–Steinberg keeps the
// grey artwork readable while pure black text stays crisp.
func dither(img image.Image) [][]byte {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	grey := make([][]float64, height)
	for y := range height {
		grey[y] = make([]float64, width)
		for x := range width {
			grey[y][x] = luminance(img.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}

	rows := make([][]byte, height)
	for y := range height {
		rows[y] = make([]byte, (width+7)/8)
		for x := range width {
			old := grey[y][x]
			value := 255.0
			if old < 128 {
				value = 0
				rows[y][x/8] |= 0x80 >> (x % 8)
			}
			spread := old - value
			if x+1 < width {
				grey[y][x+1] += spread * 7 / 16
			}
			if y+1 < height {
				if x > 0 {
					grey[y+1][x-1] += spread * 3 / 16
				}
				grey[y+1][x] += spread * 5 / 16
				if x+1 < width {
					grey[y+1][x+1] += spread * 1 / 16
				}
			}
		}
	}

	return rows
}

// Transparent pixels print as paper, not as black.
func luminance(c color.Color) float64 {
	r, g, b, a := c.RGBA()
	alpha := float64(a) / 0xffff
	lum := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 0xffff * 255

	return lum + (1-alpha)*255
}
