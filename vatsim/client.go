package vatsim

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/ryansavara/go-vatsim-data-parser/internal/httpclient"
)

const (
	DefaultDataFeedURL = "https://data.vatsim.net/v3/vatsim-data.json"
	DefaultSlurperURL  = "https://slurper.vatsim.net"
)

// Client reads the data feed and the slurper API. It is safe for concurrent
// use once constructed.
type Client struct {
	http        *httpclient.Client
	dataFeedURL string
	slurperURL  string
}

func NewClient(opts ...Option) *Client {
	client := &Client{
		http:        httpclient.New(),
		dataFeedURL: DefaultDataFeedURL,
		slurperURL:  DefaultSlurperURL,
	}
	for _, opt := range opts {
		opt(client)
	}

	return client
}

func (c *Client) GetDataFeed(ctx context.Context) (*Feed, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: nil context", ErrInvalidConfig)
	}

	var feed Feed

	err := c.http.GetJSON(ctx, c.dataFeedURL, &feed)
	if err != nil {
		return nil, fmt.Errorf("vatsim: get data feed: %w", err)
	}

	return &feed, nil
}

// GetSlurperUser returns the current connections of the user with the given
// CID. The API sends one CSV row per connection; ErrUserNotFound means the user
// has none.
func (c *Client) GetSlurperUser(ctx context.Context, cid int) (*SlurperUser, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: nil context", ErrInvalidConfig)
	}

	if cid <= 0 {
		return nil, fmt.Errorf("%w: cid %d", ErrInvalidValue, cid)
	}

	endpoint, err := url.Parse(strings.TrimSuffix(c.slurperURL, "/") + "/users/info")
	if err != nil {
		return nil, fmt.Errorf("vatsim: get slurper user: build url: %w", err)
	}

	query := endpoint.Query()
	query.Set("cid", strconv.Itoa(cid))
	endpoint.RawQuery = query.Encode()

	body, err := c.http.Get(ctx, endpoint.String())
	if err != nil {
		return nil, fmt.Errorf("vatsim: get slurper user %d: %w", cid, err)
	}

	user, err := ParseSlurperUser(body)
	if err != nil {
		return nil, fmt.Errorf("vatsim: get slurper user %d: %w", cid, err)
	}

	return user, nil
}
