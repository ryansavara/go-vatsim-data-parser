package vnas

import (
	"context"
	"fmt"

	"github.com/ryansavara/go-vatsim-data-parser/internal/httpclient"
)

// Client reads the vNAS controller feed. It is safe for concurrent use once
// constructed.
type Client struct {
	http    *httpclient.Client
	feedURL string
}

func NewClient(opts ...Option) *Client {
	client := &Client{
		http:    httpclient.New(),
		feedURL: LiveFeedURL,
	}
	for _, opt := range opts {
		opt(client)
	}

	return client
}

func (c *Client) GetControllerFeed(ctx context.Context) (*Feed, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: nil context", ErrInvalidConfig)
	}

	var feed Feed

	err := c.http.GetJSON(ctx, c.feedURL, &feed)
	if err != nil {
		return nil, fmt.Errorf("vnas: get controller feed: %w", err)
	}

	return &feed, nil
}
