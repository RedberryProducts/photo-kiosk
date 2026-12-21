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

const roastTimeout = 5 * time.Second

// Event Wi-Fi may need these tuned; DeliveryTimeout must stay under the booth's 8 s gallery budget.
const (
	requestTimeout  = 2 * time.Second
	uploadTimeout   = 4 * time.Second
	DeliveryTimeout = 7 * time.Second
)

// The server rejects longer roasts, and a long caption must never cost the guest their gallery link.
const roastLimit = 500

var (
	errNotConfigured = errors.New("cloud: SERVER_URL or KIOSK_TOKEN is not set")
	ErrNoActiveEvent = errors.New("cloud: the kiosk has no active event")
)

type Seed struct {
	Theme string   `json:"theme"`
	Cue   string   `json:"cue"`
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

// CompleteSession returns the session's gallery URL.
func (c *Client) CompleteSession(ctx context.Context, session uuid.UUID, roast string) (string, error) {
	api, err := c.api(requestTimeout)
	if err != nil {
		return "", err
	}

	if runes := []rune(roast); len(runes) > roastLimit {
		roast = string(runes[:roastLimit])
	}

	done, err := api.URLParameters("session", session.String()).
		JSON(map[string]string{"roast": roast}).
		PostJSON[struct {
		SessionGalleryURL string `json:"session_gallery_url"`
	}](ctx, c.url+"/api/v1/photo-sessions/{session}/complete")
	if err != nil {
		return "", fmt.Errorf("cloud: completing a photo session: %w", err)
	}
	if done.SessionGalleryURL == "" {
		return "", errors.New("cloud: the completed session has no gallery URL")
	}

	return done.SessionGalleryURL, nil
}

// ReportPrint tells the server a receipt was printed for the session. The server counts each session
// once, so the booth may repeat a report whose answer it never saw.
func (c *Client) ReportPrint(ctx context.Context, session uuid.UUID) error {
	api, err := c.api(requestTimeout)
	if err != nil {
		return err
	}

	_, err = api.URLParameters("session", session.String()).
		Post(ctx, c.url+"/api/v1/photo-sessions/{session}/print")
	if err != nil {
		return fmt.Errorf("cloud: reporting a print: %w", err)
	}

	return nil
}
