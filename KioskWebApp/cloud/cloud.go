// Package cloud talks to ServerWebApp on the kiosk's behalf.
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

const (
	roastTimeout       = 5 * time.Second
	leaderboardTimeout = 3 * time.Second
)

// Event Wi-Fi may need these tuned; DeliveryTimeout must stay under the booth's 8 s gallery budget.
const (
	requestTimeout  = 2 * time.Second
	uploadTimeout   = 4 * time.Second
	DeliveryTimeout = 7 * time.Second
)

// The server rejects longer roasts, and a long caption must never cost the guest their gallery link.
const roastLimit = 500

var (
	// ErrNotConfigured means the kiosk doesn't know its server, so it runs on its own.
	ErrNotConfigured = errors.New("cloud: SERVER_URL or KIOSK_TOKEN is not set")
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
		return nil, ErrNotConfigured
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

// Leader is a guest on the event's leaderboard.
type Leader struct {
	GuestID   int64  `json:"guest_id"`
	Rank      int64  `json:"rank"`
	Photos    int64  `json:"photos"`
	Thumbnail string `json:"thumbnail"` // The face as a data: URL
}

// Page asks for Limit guests of the leaderboard of a photo session's event,
// from place Offset on (0 is first).
type Page struct {
	Session uuid.UUID `json:"session"`
	Offset  int       `json:"offset"`
	Limit   int       `json:"limit"`
}

// Board is a page of the event's leaderboard, how many guests it holds,
// and the places of the guests in the session's photos.
type Board struct {
	Guests   []Leader `json:"data"`
	Total    int64    `json:"total"`
	InPhotos []Leader `json:"in_photos"`
	Waiting  int64    `json:"waiting"` // The session's photos the server hasn't recognized yet
}

// Leaderboard returns a page of the leaderboard a photo session's guests are on.
func (c *Client) Leaderboard(ctx context.Context, page Page) (Board, error) {
	api, err := c.api(leaderboardTimeout)
	if err != nil {
		return Board{}, err
	}

	query := url.Values{}
	if page.Offset > 0 {
		query.Set("offset", strconv.Itoa(page.Offset))
	}
	if page.Limit > 0 {
		query.Set("limit", strconv.Itoa(page.Limit))
	}
	board, err := api.URLParameters("session", page.Session.String()).
		Query(query).
		GetJSON[Board](ctx, c.url+"/api/v1/photo-sessions/{session}/leaderboard")
	if err != nil {
		return Board{}, fmt.Errorf("cloud: fetching the leaderboard: %w", err)
	}

	return board, nil
}
