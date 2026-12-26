package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"uuid"

	"go.laravel.com/httpclient"
)

// Longer than the server's own 20 seconds for the model...
const roastTimeout = 22 * time.Second

// Only foreground delivery has the booth's eight-second deadline. Background uploads can take longer.
const (
	requestTimeout  = 2 * time.Second
	uploadTimeout   = 45 * time.Second
	DeliveryTimeout = 7 * time.Second
)

// The server rejects longer roasts and damage report parts, and a long caption must never cost the guest their
// gallery link.
const (
	roastLimit  = 500
	damageLimit = 200
)

// Damage is the rest of the damage report printed under the roast, which the visit's page shows too.
type Damage struct {
	ItemA      string `json:"item_a"`
	ItemB      string `json:"item_b"`
	Condition  string `json:"condition"`
	Repair     string `json:"repair"`
	Warranty   string `json:"warranty"`
	BrightSide string `json:"bright_side"`
}

// sendable is the report as the server takes it: every part cut to its limit, or nil when a part is missing, since
// the server refuses a report with a gap and the guest would lose their gallery link over it.
func (d *Damage) sendable() *Damage {
	if d == nil {
		return nil
	}
	cut := *d
	for _, part := range []*string{&cut.ItemA, &cut.ItemB, &cut.Condition, &cut.Repair, &cut.Warranty, &cut.BrightSide} {
		if strings.TrimSpace(*part) == "" {
			return nil
		}
		*part = truncate(strings.ReplaceAll(*part, "\r\n", "\n"), damageLimit)
	}

	return &cut
}

func truncate(text string, limit int) string {
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit])
	}

	return text
}

var errNotConfigured = errors.New("cloud: SERVER_URL or KIOSK_TOKEN is not set")

type Seed struct {
	Theme string   `json:"theme"`
	Cue   string   `json:"cue"`
	Avoid []string `json:"avoid"`
}

type Client struct {
	url              string
	galleryURL       string
	token            string
	printingDisabled atomic.Bool
	unassigned       atomic.Bool
	changesMu        sync.Mutex
	changes          chan struct{}
}

func NewClient(url, token, galleryURL string) *Client {
	if galleryURL == "" {
		galleryURL = url
	}
	return &Client{
		url:        strings.TrimRight(url, "/"),
		token:      token,
		galleryURL: strings.TrimRight(galleryURL, "/"),
	}
}

func (c *Client) api(timeout time.Duration) (*httpclient.Client, error) {
	if c.url == "" || c.token == "" {
		return nil, errNotConfigured
	}

	return httpclient.Token(c.token).Timeout(timeout).AcceptJSON().EnsureSuccessful(), nil
}

func (c *Client) Roast(ctx context.Context, seed Seed) (json.RawMessage, error) {
	api, err := c.api(roastTimeout)
	if err != nil {
		return nil, err
	}

	res, err := api.JSON(seed).Post(ctx, c.url+"/api/v1/roasts")
	if err != nil {
		return nil, fmt.Errorf("cloud: requesting a roast: %w", err)
	}

	return json.RawMessage(res.Text()), nil
}

// Assigned keeps the last answer during outages. A cold offline start can still
// take photos, but a known unassigned kiosk stays blocked until confirmed active.
func (c *Client) Assigned(ctx context.Context) bool {
	settings, err := c.Kiosk(ctx)
	if err == nil {
		c.unassigned.Store(settings.EventID == nil)
	} else if errors.Is(err, errNotConfigured) {
		c.unassigned.Store(true)
	} else if status, ok := errors.AsType[*httpclient.StatusError](err); ok {
		if status.Response.Status == http.StatusUnauthorized || status.Response.Status == http.StatusForbidden {
			c.unassigned.Store(true)
		}
	}
	return !c.unassigned.Load()
}

// Each open browser waits on the same channel. A notification invalidates the
// current answer and wakes them all, including a check already in flight.
func (c *Client) AssignmentChanges() <-chan struct{} {
	c.changesMu.Lock()
	defer c.changesMu.Unlock()
	if c.changes == nil {
		c.changes = make(chan struct{})
	}
	return c.changes
}

func (c *Client) AssignmentChanged() {
	c.changesMu.Lock()
	defer c.changesMu.Unlock()
	if c.changes != nil {
		close(c.changes)
		c.changes = nil
	}
}

type Kiosk struct {
	EventID          *int64 `json:"event_id"`
	PrintingDisabled bool   `json:"printing_disabled"`
}

func (c *Client) Kiosk(ctx context.Context) (Kiosk, error) {
	api, err := c.api(requestTimeout)
	if err != nil {
		return Kiosk{}, err
	}
	settings, err := api.GetJSON[Kiosk](ctx, c.url+"/api/v1/kiosk/me")
	if err == nil {
		c.printingDisabled.Store(settings.PrintingDisabled)
	}
	settings.PrintingDisabled = c.printingDisabled.Load()
	return settings, err
}

func (c *Client) StartSession(ctx context.Context, session uuid.UUID, capturedAt time.Time) error {
	api, err := c.api(requestTimeout)
	if err != nil {
		return err
	}

	_, err = api.JSON(map[string]any{"session_id": session.String(), "captured_at": capturedAt}).
		Post(ctx, c.url+"/api/v1/offline-photo-sessions")
	if err != nil {
		return fmt.Errorf("cloud: starting a photo session: %w", err)
	}

	return nil
}

func (c *Client) UploadPhoto(ctx context.Context, session uuid.UUID, position int, photo httpclient.Attachment, capturedAt time.Time) error {
	api, err := c.api(uploadTimeout)
	if err != nil {
		return err
	}

	_, err = api.Attach("photo", photo).
		Form(url.Values{
			"photo_session_id": {session.String()},
			"position":         {strconv.Itoa(position)},
			"captured_at":      {capturedAt.Format(time.RFC3339Nano)},
		}).
		Post(ctx, c.url+"/api/v1/photos")
	if err != nil {
		return fmt.Errorf("cloud: uploading photo %d: %w", position, err)
	}

	return nil
}

// Completed is a delivered session: its gallery URL, and the report number the receipt prints.
type Completed struct {
	SessionID         string `json:"session_id"`
	Status            string `json:"status"`
	PrintingDisabled  bool   `json:"-"`
	SessionGalleryURL string `json:"session_gallery_url"`
	ReportNumber      *int   `json:"report_number"`
}

// CompleteSession closes the session on the server, with the roast and the rest of the damage report.
func (c *Client) CompleteSession(ctx context.Context, session uuid.UUID, roast string, damage *Damage) (Completed, error) {
	api, err := c.api(requestTimeout)
	if err != nil {
		return Completed{}, err
	}

	body := map[string]any{"roast": truncate(roast, roastLimit)}
	if damage := damage.sendable(); damage != nil {
		body["damage"] = damage
	}
	done, err := api.URLParameters("session", session.String()).
		JSON(body).
		PostJSON[Completed](ctx, c.url+"/api/v1/photo-sessions/{session}/complete")
	if err != nil {
		return Completed{}, fmt.Errorf("cloud: completing a photo session: %w", err)
	}
	if done.SessionID != session.String() || done.Status != "completed" || !strings.HasSuffix(done.SessionGalleryURL, "/s/k-"+session.String()) {
		return Completed{}, errors.New("cloud: unexpected session completion")
	}

	return done, nil
}
