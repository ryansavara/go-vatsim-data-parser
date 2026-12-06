package vatsim

import (
	"context"
	"fmt"
	"time"

	"github.com/ryansavara/go-vatsim-data-parser/internal/httpclient"
	"github.com/ryansavara/go-vatsim-data-parser/internal/watcher"
)

// MinWatchInterval is the shortest interval accepted by WatchDataFeed. The feed
// is regenerated every 15 seconds and served with cache-control: max-age=15.
const MinWatchInterval = 15 * time.Second

// FeedCache holds the HTTP cache validators of the last data feed response, so a
// repeated request can be answered with 304 Not Modified. The zero value is
// ready to use. A cache must not be shared between concurrent callers.
type FeedCache struct {
	validators httpclient.Validators
}

// GetDataFeedIfChanged fetches the feed unless the server reports it unchanged.
// When changed is false the returned feed is nil and no body was transferred,
// which makes repeated polling inexpensive.
func (c *Client) GetDataFeedIfChanged(ctx context.Context, cache *FeedCache) (*Feed, bool, error) {
	if ctx == nil {
		return nil, false, fmt.Errorf("%w: nil context", ErrInvalidConfig)
	}

	var validators *httpclient.Validators
	if cache != nil {
		validators = &cache.validators
	}

	var feed Feed

	resp, err := c.http.GetJSONIfChanged(ctx, c.dataFeedURL, validators, &feed)
	if err != nil {
		return nil, false, fmt.Errorf("vatsim: get data feed: %w", err)
	}

	if resp.NotModified {
		return nil, false, nil
	}

	return &feed, true, nil
}

// FeedUpdate is one delivery from WatchDataFeed. Value holds the decoded feed and
// is nil when Err is set.
type FeedUpdate = watcher.Result[Feed]

// WatchDataFeed polls the data feed every interval and delivers snapshots on a
// channel.
//
// The first fetch happens immediately. Fetches never overlap, so a fetch slower
// than interval delays the next one. Responses the server reports unchanged are
// not delivered, and neither are snapshots whose update timestamp repeats, so a
// delivery always carries new data.
//
// The channel holds only the latest snapshot: a consumer slower than the interval
// misses intermediate snapshots, counted in FeedUpdate.Coalesced. Errors are
// delivered on the same channel and polling continues. The channel is closed when
// ctx is done.
func (c *Client) WatchDataFeed(ctx context.Context, interval time.Duration) (<-chan FeedUpdate, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: nil context", ErrInvalidConfig)
	}

	if interval < MinWatchInterval {
		return nil, fmt.Errorf("%w: interval %s is below the %s minimum", ErrInvalidConfig, interval, MinWatchInterval)
	}

	return watcher.Run(ctx, interval, c.dataFeedFetcher(&FeedCache{})), nil
}

func (c *Client) dataFeedFetcher(cache *FeedCache) watcher.Fetch[Feed] {
	var last time.Time

	return func(ctx context.Context) (*Feed, bool, error) {
		feed, changed, err := c.GetDataFeedIfChanged(ctx, cache)
		if err != nil {
			return nil, false, err
		}

		if !changed {
			return nil, false, nil
		}

		if !last.IsZero() && feed.General.UpdateTimestamp.Equal(last) {
			return nil, false, nil
		}

		last = feed.General.UpdateTimestamp

		return feed, true, nil
	}
}
