package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/httpclient"
)

// Longer than the server's own 4.5 seconds for the model...
const roastTimeout = 5 * time.Second

// Event Wi-Fi may need these tuned; DeliveryTimeout must stay under the booth's 8 s gallery budget.
const (
	requestTimeout  = 2 * time.Second
	uploadTimeout   = 4 * time.Second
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

var (
	errNotConfigured = errors.New("cloud: SERVER_URL or KIOSK_TOKEN is not set")
	ErrNoActiveEvent = errors.New("cloud: the kiosk has no active event")
)

type Seed struct {
	Theme string   `json:"theme"`
	Scene string   `json:"scene"`
	Shape string   `json:"shape"`
	Avoid []string `json:"avoid"`
}

type Client struct {
	url   string
	token string
}

func NewClient(url, token string) *Client {
	return &Client{url: strings.TrimRight(url, "/"), token: token}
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

func (c *Client) ActiveEvent(ctx context.Context) (int64, error) {
	api, err := c.api(requestTimeout)
	if err != nil {
		return 0, err
	}

	me, err := api.GetJSON[struct {
		EventID *int64 `json:"event_id"`
	}](ctx, c.url+"/api/v1/kiosk/me")
	if err != nil {
		return 0, fmt.Errorf("cloud: reading the active event: %w", err)
	}
	if me.EventID == nil {
		return 0, ErrNoActiveEvent
	}

	return *me.EventID, nil
}

func (c *Client) StartSession(ctx context.Context, session uuid.UUID, eventID int64) error {
	api, err := c.api(requestTimeout)
	if err != nil {
		return err
	}

	_, err = api.JSON(map[string]any{"session_id": session.String(), "event_id": eventID}).
		Post(ctx, c.url+"/api/v1/photo-sessions")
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
			"captured_at":      {capturedAt.Format(time.RFC3339)},
		}).
		Post(ctx, c.url+"/api/v1/photos")
	if err != nil {
		return fmt.Errorf("cloud: uploading photo %d: %w", position, err)
	}

	return nil
}

// Completed is a delivered session: its gallery URL, and the report number the receipt prints.
type Completed struct {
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
	if done.SessionGalleryURL == "" {
		return Completed{}, errors.New("cloud: the completed session has no gallery URL")
	}

	return done, nil
}
