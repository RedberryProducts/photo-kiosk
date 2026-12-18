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

	"go.laravel.com/httpclient"
)

const (
	roastTimeout       = 5 * time.Second
	uploadTimeout      = 20 * time.Second
	leaderboardTimeout = 3 * time.Second
)

// ErrNotConfigured means the kiosk doesn't know its server, so it runs on its own.
var ErrNotConfigured = errors.New("cloud: SERVER_URL, KIOSK_TOKEN or KIOSK_EVENT_ID is not set")

var errNotConfigured = errors.New("cloud: SERVER_URL or KIOSK_TOKEN is not set")

type Seed struct {
	Theme string   `json:"theme"`
	Cue   string   `json:"cue"`
	Avoid []string `json:"avoid"`
}

type Client struct {
	url     string
	token   string
	eventID int64
}

func NewClient(url, token string, eventID int64) *Client {
	return &Client{url: strings.TrimRight(url, "/"), token: token, eventID: eventID}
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
	if !c.configured() {
		return ErrNotConfigured
	}

	res, err := httpclient.Token(c.token).
		Timeout(uploadTimeout).
		AcceptJSON().
		Attach("photo", httpclient.AttachData(photo.Data, photo.Name)).
		Form(url.Values{
			"event_id":        {strconv.FormatInt(c.eventID, 10)},
			"client_photo_id": {photo.ID},
			"captured_at":     {photo.CapturedAt.UTC().Format(time.RFC3339)},
			"leaderboard":     {strconv.FormatBool(photo.Leaderboard)},
		}).
		Post(ctx, c.url+"/api/v1/photos")
	if err != nil {
		return fmt.Errorf("cloud: uploading a photo: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return fmt.Errorf("cloud: uploading a photo: %w", err)
	}

	return nil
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
	if !c.configured() {
		return Board{}, ErrNotConfigured
	}

	query := url.Values{"photos": {page.Photos}}
	if page.Limit > 0 {
		query.Set("offset", strconv.Itoa(page.Offset))
		query.Set("limit", strconv.Itoa(page.Limit))
	}
	res, err := httpclient.Token(c.token).
		Timeout(leaderboardTimeout).
		AcceptJSON().
		Get(ctx, fmt.Sprintf("%s/api/v1/events/%d/leaderboard?%s", c.url, c.eventID, query.Encode()))
	if err != nil {
		return Board{}, fmt.Errorf("cloud: fetching the leaderboard: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return Board{}, fmt.Errorf("cloud: fetching the leaderboard: %w", err)
	}

	board, err := res.JSON[Board]()
	if err != nil {
		return Board{}, fmt.Errorf("cloud: reading the leaderboard: %w", err)
	}

	return board, nil
}

func (c *Client) configured() bool {
	return c.url != "" && c.token != "" && c.eventID != 0
}

func (c *Client) Roast(ctx context.Context, seed Seed) (json.RawMessage, error) {
	if c.url == "" || c.token == "" {
		return nil, errNotConfigured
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
