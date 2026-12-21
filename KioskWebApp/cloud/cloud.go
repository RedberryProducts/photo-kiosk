// Package cloud talks to ServerWebApp on the kiosk's behalf.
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
	"time"

	"go.laravel.com/httpclient"
)

const (
	roastTimeout  = 5 * time.Second
	uploadTimeout = 15 * time.Second
	// A photo may be sent a few times while the server stumbles, but no longer than this in all.
	uploadTotalTimeout = 40 * time.Second
	leaderboardTimeout = 3 * time.Second
	identityTimeout    = 3 * time.Second
	// How long the kiosk trusts the event the server last named before asking again.
	eventFor = time.Minute
)

var (
	// ErrNotConfigured means the kiosk doesn't know its server, so it runs on its own.
	ErrNotConfigured = errors.New("cloud: SERVER_URL or KIOSK_TOKEN is not set")
	// ErrNoEvent means the server has the kiosk at no event that is on now, so it runs on its own.
	ErrNoEvent = errors.New("cloud: the server has this kiosk at no event that is on now")
)

type Seed struct {
	Theme string   `json:"theme"`
	Cue   string   `json:"cue"`
	Avoid []string `json:"avoid"`
}

type Client struct {
	url   string
	token string

	mu      sync.Mutex
	eventID int64
	eventAt time.Time
}

func NewClient(url, token string) *Client {
	return &Client{url: strings.TrimRight(url, "/"), token: token}
}

// event is the event the server has this kiosk at now. An admin assigns
// kiosks to events on the server, so the kiosk asks rather than being told.
func (c *Client) event(ctx context.Context) (int64, error) {
	if c.url == "" || c.token == "" {
		return 0, ErrNotConfigured
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.eventID != 0 && time.Since(c.eventAt) < eventFor {
		return c.eventID, nil
	}

	res, err := httpclient.Token(c.token).
		Timeout(identityTimeout).
		AcceptJSON().
		Get(ctx, c.url+"/api/v1/kiosk/me")
	if err != nil {
		return 0, fmt.Errorf("cloud: asking for the kiosk's event: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return 0, fmt.Errorf("cloud: asking for the kiosk's event: %w", err)
	}
	me, err := res.JSON[struct {
		EventID *int64 `json:"event_id"`
	}]()
	if err != nil {
		return 0, fmt.Errorf("cloud: reading the kiosk's event: %w", err)
	}
	if me.EventID == nil {
		return 0, ErrNoEvent
	}
	c.eventID, c.eventAt = *me.EventID, time.Now()

	return c.eventID, nil
}

// forget drops the event the server named, so the next call asks again:
// a refused request may mean the kiosk was moved to another event.
func (c *Client) forget() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.eventID = 0
}

// Photo is one picture the booth took. ID stays the same when it is sent
// again, so the server stores it once. Only photos marked Leaderboard count
// the guests in them.
type Photo struct {
	ID          string
	Data        []byte
	Name        string
	CapturedAt  time.Time
	Leaderboard bool
}

// Upload stores a photo on the server, which then recognizes the people in it.
func (c *Client) Upload(ctx context.Context, photo Photo) error {
	err := c.upload(ctx, photo)
	status, refused := errors.AsType[*httpclient.StatusError](err)
	if refused && status.Response.Status < http.StatusInternalServerError {
		// The kiosk may have been moved to another event, so it asks again...
		c.forget()
		if status.Response.Status == http.StatusForbidden {
			err = c.upload(ctx, photo)
		}
	}

	return err
}

func (c *Client) upload(ctx context.Context, photo Photo) error {
	eventID, err := c.event(ctx)
	if err != nil {
		return err
	}

	// Sending a photo again is safe: the server stores a photo ID once. Retry
	// makes any refusal an error.
	_, err = httpclient.Token(c.token).
		Timeout(uploadTimeout).
		Retry(3, time.Second, 3*time.Second).
		RetryWhen(stumbled).
		TotalTimeout(uploadTotalTimeout).
		AcceptJSON().
		Attach("photo", httpclient.AttachData(photo.Data, photo.Name)).
		Form(url.Values{
			"event_id":        {strconv.FormatInt(eventID, 10)},
			"client_photo_id": {photo.ID},
			"captured_at":     {photo.CapturedAt.UTC().Format(time.RFC3339)},
			"leaderboard":     {strconv.FormatBool(photo.Leaderboard)},
		}).
		Post(ctx, c.url+"/api/v1/photos")
	if err != nil {
		return fmt.Errorf("cloud: uploading a photo: %w", err)
	}

	return nil
}

// stumbled reports whether a request failed in a way that may pass on its
// own: the server was out of reach or had trouble, rather than refused it.
func stumbled(err error, _ int) bool {
	if _, unreachable := errors.AsType[*httpclient.ConnectionError](err); unreachable {
		return true
	}
	status, ok := errors.AsType[*httpclient.StatusError](err)

	return ok && status.Response.Status >= http.StatusInternalServerError
}

// Leader is a guest on the event's leaderboard.
type Leader struct {
	GuestID   int64  `json:"guest_id"`
	Rank      int64  `json:"rank"`
	Photos    int64  `json:"photos"`
	Thumbnail string `json:"thumbnail"` // The face as a data: URL
}

// Page asks for Limit guests of the leaderboard from place Offset on (0 is
// first), and the places of the guests in the photos with the IDs in Photos.
type Page struct {
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
	Photos string `json:"photos"` // Separated by commas
}

// Board is a page of the event's leaderboard, how many guests it holds,
// and the places of the guests in a turn's photos.
type Board struct {
	Guests   []Leader `json:"data"`
	Total    int64    `json:"total"`
	InPhotos []Leader `json:"in_photos"`
	Waiting  int64    `json:"waiting"` // The turn's photos the server hasn't recognized yet
}

// Leaderboard returns a page of the event's leaderboard.
func (c *Client) Leaderboard(ctx context.Context, page Page) (Board, error) {
	eventID, err := c.event(ctx)
	if err != nil {
		return Board{}, err
	}

	query := url.Values{"photos": {page.Photos}}
	if page.Offset > 0 {
		query.Set("offset", strconv.Itoa(page.Offset))
	}
	if page.Limit > 0 {
		query.Set("limit", strconv.Itoa(page.Limit))
	}
	res, err := httpclient.Token(c.token).
		Timeout(leaderboardTimeout).
		AcceptJSON().
		Get(ctx, fmt.Sprintf("%s/api/v1/events/%d/leaderboard?%s", c.url, eventID, query.Encode()))
	if err != nil {
		return Board{}, fmt.Errorf("cloud: fetching the leaderboard: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		c.forget()
		return Board{}, fmt.Errorf("cloud: fetching the leaderboard: %w", err)
	}

	board, err := res.JSON[Board]()
	if err != nil {
		return Board{}, fmt.Errorf("cloud: reading the leaderboard: %w", err)
	}

	return board, nil
}

func (c *Client) Roast(ctx context.Context, seed Seed) (json.RawMessage, error) {
	if c.url == "" || c.token == "" {
		return nil, ErrNotConfigured
	}

	res, err := httpclient.Token(c.token).
		Timeout(roastTimeout).
		AcceptJSON().
		JSON(seed).
		Post(ctx, c.url+"/api/v1/roasts")
	if err != nil {
		return nil, fmt.Errorf("cloud: requesting a roast: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return nil, fmt.Errorf("cloud: requesting a roast: %w", err)
	}

	return json.RawMessage(res.Text()), nil
}
