package vatsim

import (
	"net/http"
	"time"
)

type Option func(*Client)

func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.http.HTTP = h
		}
	}
}

// WithTimeout bounds each attempt, also when a custom http.Client is used.
// Zero disables the deadline.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.http.Timeout = d }
}

func WithRetry(count int, delay time.Duration) Option {
	return func(c *Client) {
		c.http.Retries = max(count, 0)
		c.http.RetryDelay = max(delay, 0)
	}
}

func WithDataFeedURL(u string) Option {
	return func(c *Client) {
		if u != "" {
			c.dataFeedURL = u
		}
	}
}

func WithSlurperURL(u string) Option {
	return func(c *Client) {
		if u != "" {
			c.slurperURL = u
		}
	}
}
