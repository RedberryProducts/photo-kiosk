package cloud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"uuid"

	"go.laravel.com/httpclient"
	"go.laravel.com/task"
)

type Visit struct {
	Types      [2]string `json:"types"`
	ID         uuid.UUID `json:"session_id"`
	CapturedAt time.Time `json:"captured_at"`
	Roast      string    `json:"roast"`
	Damage     *Damage   `json:"damage,omitempty"`
}

func (v Visit) filename(slot int) string {
	ext := ".jpg"
	if v.Types[slot-1] == "image/png" {
		ext = ".png"
	}
	return fmt.Sprintf("photo-%d%s", slot, ext)
}

type Queue struct {
	root    string
	client  *Client
	busy    sync.Map
	startup sync.Once
}

func NewQueue(root string, client *Client) *Queue {
	return &Queue{root: root, client: client}
}

// Submit publishes the visit on disk before any network I/O. A pending visit
// already has its permanent URL, even if this is the booth's first boot.
func (q *Queue) Submit(ctx context.Context, v Visit, a, b io.Reader) (Completed, error) {
	if q.client.url == "" || q.client.token == "" {
		return Completed{}, errNotConfigured
	}
	if v.ID[6]>>4 != 4 || v.ID[8]>>6 != 2 {
		return Completed{}, errors.New("expected a random UUID")
	}
	q.startup.Do(q.cleanupStaging)
	if _, busy := q.busy.LoadOrStore(v.ID, true); busy {
		return Completed{}, errors.New("visit already being saved")
	}
	defer q.busy.Delete(v.ID)
	dir := filepath.Join(q.root, v.ID.String())
	_, statErr := os.Stat(dir)
	resuming := statErr == nil
	if resuming {
		var err error
		v, err = loadVisit(dir, v.ID)
		if err != nil {
			return Completed{}, err
		}
		if err := syncDir(q.root); err != nil {
			return Completed{}, err
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return Completed{}, statErr
	} else if err := q.save(dir, v, a, b); err != nil {
		return Completed{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, DeliveryTimeout)
	defer cancel()
	settings, err := q.client.Kiosk(ctx)
	var done Completed
	if err == nil {
		// A lost completion response can be recovered after the event ends.
		if settings.EventID == nil && !resuming {
			return Completed{}, errors.New("cloud: no active event")
		}
		done, err = q.send(ctx, dir, v)
	}
	if err != nil {
		if !transientDeliveryError(err) {
			return Completed{}, err
		}
		slog.WarnContext(ctx, "Photos saved for retry", "error", err)
		done = Completed{SessionGalleryURL: q.client.galleryURL + "/s/k-" + v.ID.String()}
	}
	done.PrintingDisabled = settings.PrintingDisabled
	return done, nil
}

func transientDeliveryError(err error) bool {
	if status, ok := errors.AsType[*httpclient.StatusError](err); ok {
		code := status.Response.Status
		return code == http.StatusRequestTimeout || code == http.StatusTooEarly || code == http.StatusTooManyRequests || code >= 500
	}
	return connectionFailure(err)
}

func connectionFailure(err error) bool {
	var connection *httpclient.ConnectionError
	var networkError *net.OpError
	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &connection) || errors.As(err, &networkError)
}

func (q *Queue) save(dir string, v Visit, a, b io.Reader) error {
	if err := makeQueueDir(filepath.Clean(q.root)); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(q.root, ".saving-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	for i, photo := range []io.Reader{a, b} {
		if err := writeFile(filepath.Join(staging, v.filename(i+1)), photo); err != nil {
			return err
		}
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(staging, "data.json"), bytes.NewReader(data)); err != nil {
		return err
	}
	if err := syncDir(staging); err != nil {
		return err
	}
	if err := os.Rename(staging, dir); err != nil {
		return err
	}
	return syncDir(q.root)
}

func syncDir(path string) error {
	d, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

func makeQueueDir(path string) error {
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	parent := filepath.Dir(path)
	if err := makeQueueDir(parent); err != nil {
		return err
	}
	if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return syncDir(parent)
}

// Run once before this booth can start any saves. Only remove files owned by the queue.
func (q *Queue) cleanupStaging() {
	entries, err := os.ReadDir(q.root)
	if err != nil {
		return
	}
	for _, entry := range entries {
		suffix, ok := strings.CutPrefix(entry.Name(), ".saving-")
		if !ok || !entry.IsDir() {
			continue
		}
		if _, err := strconv.ParseUint(suffix, 10, 32); err != nil {
			continue
		}
		dir := filepath.Join(q.root, entry.Name())
		if err := clean(dir); err != nil {
			slog.Warn("Could not remove unfinished save", "error", err)
		}
	}
}

func writeFile(path string, r io.Reader) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}

func (q *Queue) Retry(ctx context.Context) error {
	q.startup.Do(q.cleanupStaging)
	entries, err := os.ReadDir(q.root)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		id, err := uuid.Parse(entry.Name())
		if !entry.IsDir() || err != nil || id.String() != entry.Name() {
			continue
		}
		if _, busy := q.busy.LoadOrStore(id, true); busy {
			continue
		}
		err = q.retryVisit(ctx, id)
		q.busy.Delete(id)
		if err != nil {
			slog.WarnContext(ctx, "Photo upload still pending", "error", err)
			// A disconnected booth may have hundreds of visits. Avoid a
			// separate network timeout for every folder during the outage.
			if connectionFailure(err) {
				return nil
			}
		}
	}
	return nil
}

func (q *Queue) retryVisit(ctx context.Context, id uuid.UUID) error {
	dir := filepath.Join(q.root, id.String())
	if _, err := os.Stat(filepath.Join(dir, "uploaded.json")); err == nil {
		return clean(dir)
	}
	v, err := loadVisit(dir, id)
	if err != nil {
		return err
	}
	_, err = q.send(ctx, dir, v)
	return err
}

func loadVisit(dir string, id uuid.UUID) (Visit, error) {
	path := filepath.Join(dir, "data.json")
	// Upgrade captures saved before the metadata file was renamed.
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err := os.Rename(filepath.Join(dir, "pending.json"), path); err != nil {
			return Visit{}, err
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Visit{}, err
	}
	var v Visit
	if err := json.Unmarshal(data, &v); err != nil {
		return Visit{}, err
	}
	if v.ID != id || v.CapturedAt.IsZero() {
		return Visit{}, errors.New("invalid pending visit")
	}
	return v, nil
}

func (q *Queue) send(ctx context.Context, dir string, v Visit) (Completed, error) {
	if err := q.client.StartSession(ctx, v.ID, v.CapturedAt); err != nil {
		return Completed{}, err
	}
	upload := func(slot int) func(context.Context) error {
		return func(ctx context.Context) error {
			path, err := filepath.Abs(filepath.Join(dir, v.filename(slot)))
			if err != nil {
				return err
			}
			file := httpclient.AttachFile(path).WithMime(v.Types[slot-1])
			return q.client.UploadPhoto(ctx, v.ID, slot, file, v.CapturedAt)
		}
	}
	if err := task.Run(ctx, upload(1), upload(2)); err != nil {
		return Completed{}, err
	}
	done, err := q.client.CompleteSession(ctx, v.ID, v.Roast, v.Damage)
	if err != nil {
		return Completed{}, err
	}
	// A restart during cleanup should resume deletion without another upload.
	if err := os.Rename(filepath.Join(dir, "data.json"), filepath.Join(dir, "uploaded.json")); err != nil {
		slog.WarnContext(ctx, "Could not mark visit delivered", "error", err)
	} else if err := clean(dir); err != nil {
		slog.WarnContext(ctx, "Could not remove delivered files", "error", err)
	}
	return done, nil
}

func clean(dir string) error {
	for _, name := range []string{"photo-1.jpg", "photo-2.jpg", "photo-1.png", "photo-2.png", "data.json", "uploaded.json"} {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return os.Remove(dir)
}
