// Package printer sends receipts to the booth's USB thermal printer as ESC/POS raster images.
package printer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// Dots is the printable width of 80 mm paper at 203 dpi.
const Dots = 576

// Cheap receipt printers buffer a whole raster command before printing it and lose bytes when it is bigger
// than their buffer, so the image goes out in short bands.
const bandRows = 24

// The device path sends one whole band per write and waits after each, slower than the paper moves (at most
// about 85 mm/s), so bands don't pile up in the printer's small buffer. A band that loses bytes swallows the
// start of the next one, whose rest then prints as a line or two of text.
var (
	bandPause  = 35 * time.Millisecond
	resetPause = 50 * time.Millisecond
)

// tailLines is the blank paper fed before the cut, about 4 mm a line. The blade sits roughly 1.5 cm past the
// print head, so 8 lines leave about 2 cm below the text. Guests pull the receipt out by this end,
// so it must be long enough to hold without tearing through the QR code just above it.
const tailLines = 8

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
	// JobFile turns on debugging: it keeps a copy of the last job, so a garbled receipt can be sent again by
	// hand, and logs the printer's status, which can take seconds on a printer that doesn't answer.
	JobFile string

	// Two jobs written at once would mix their bytes on the device.
	mu sync.Mutex
}

func New(device, queue string) *Printer {
	return &Printer{Device: device, Queue: queue}
}

// Print skips a job whose context has ended: the booth has already given up on it, and paper that comes
// out later would land in the next guest's session.
func (p *Printer) Print(ctx context.Context, img image.Image) error {
	parts, err := encode(img)
	if err != nil {
		return err
	}
	job := bytes.Join(parts, nil)
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.JobFile != "" {
		if err := os.WriteFile(p.JobFile, job, 0o600); err != nil {
			slog.WarnContext(ctx, "Could not save the print job.", "error", err)
		}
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

	// Opened in blocking mode on purpose: os.OpenFile puts a pollable device like usblp in non-blocking
	// mode, and a write that has started must reach the printer whole.
	fd, err := syscall.Open(p.Device, syscall.O_WRONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("printer: open %s: %w", p.Device, err)
	}
	portStatus := func() string {
		if p.JobFile == "" {
			return "off"
		}
		return status(fd)
	}
	before := portStatus()
	start := time.Now()
	// The job is never cut short once it has started: half a raster band leaves the printer reading
	// the next job as text.
	sent, slowest, err := write(lineprinter(fd), parts)
	// Garbled paper is not an error to Linux, so every job leaves a line to compare good and bad prints.
	slog.InfoContext(ctx, "Sent a receipt to the printer.", "device", p.Device, "bytes", len(job), "sent", sent,
		"took", time.Since(start), "slowest_write", slowest, "status_before", before, "status_after", portStatus(), "error", err)
	if err != nil {
		syscall.Close(fd)
		return fmt.Errorf("printer: write %s: %w after %d of %d bytes", p.Device, err, sent, len(job))
	}

	return syscall.Close(fd)
}

// lineprinter writes to the device without os.File, which repeats an interrupted write: see uninterrupted.
type lineprinter int

func (fd lineprinter) Write(data []byte) (sent int, err error) {
	err = uninterrupted(func() error {
		for sent < len(data) {
			n, err := syscall.Write(int(fd), data[sent:])
			if err != nil {
				return err
			}
			if n == 0 {
				return io.ErrUnexpectedEOF
			}
			sent += n
		}
		return nil
	})

	return sent, err
}

// write returns how much was sent and the slowest single write: a slow one means the printer made us wait.
func write(w io.Writer, parts [][]byte) (sent int, slowest time.Duration, err error) {
	for i, part := range parts {
		start := time.Now()
		n, err := w.Write(part)
		sent += n
		slowest = max(slowest, time.Since(start))
		if err != nil {
			return sent, slowest, err
		}
		if i == 0 {
			time.Sleep(resetPause)
		} else {
			time.Sleep(bandPause)
		}
	}
	return sent, slowest, nil
}

// Encode builds the whole print job: reset, the dithered image, a blank tail to hold and a cut.
func Encode(img image.Image) ([]byte, error) {
	parts, err := encode(img)
	return bytes.Join(parts, nil), err
}

// encode keeps the job in the parts that must reach the printer whole: the reset, each band, and the cut.
func encode(img image.Image) ([][]byte, error) {
	bounds := img.Bounds()
	if err := Fits(bounds.Dx(), bounds.Dy()); err != nil {
		return nil, err
	}

	rows := dither(img)
	parts := [][]byte{{0x1b, 0x40}}
	for top := 0; top < len(rows); top += bandRows {
		parts = append(parts, raster(rows[top:min(top+bandRows, len(rows))]))
	}
	// GS V 0, the plain cut: the booth's printer didn't cut on GS V 66, which also feeds to the blade.
	return append(parts, []byte{0x1b, 0x64, tailLines, 0x1d, 0x56, 0x00}), nil
}

// raster leaves out the blank paper right of the band's last black dot, so there is less data to lose.
func raster(band [][]byte) []byte {
	width := 1
	for _, row := range band {
		width = max(width, len(bytes.TrimRight(row, "\x00")))
	}
	command := []byte{0x1d, 0x76, 0x30, 0x00, byte(width), byte(width >> 8), byte(len(band)), byte(len(band) >> 8)}
	for _, row := range band {
		command = append(command, row[:width]...)
	}

	return command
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
