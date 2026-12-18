package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

const roastTimeout = 5 * time.Second

var errNotConfigured = errors.New("cloud: SERVER_URL or KIOSK_TOKEN is not set")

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
