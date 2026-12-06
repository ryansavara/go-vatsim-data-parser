package vnas

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestWatchControllerFeedRejectsInvalidConfig(t *testing.T) {
	client := NewClient()

	for _, interval := range []time.Duration{
		-time.Second, 0, time.Second, MinWatchInterval - time.Millisecond,
	} {
		_, err := client.WatchControllerFeed(context.Background(), interval)
		if !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("interval %s: error = %v, want ErrInvalidConfig", interval, err)
		}
	}

	var nilContext context.Context

	_, err := client.WatchControllerFeed(nilContext, MinWatchInterval)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("nil context: error = %v, want ErrInvalidConfig", err)
	}
}

func TestWatchControllerFeedDeliversImmediately(t *testing.T) {
	srv, calls := newFeedServer(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	updates, err := NewClient(WithFeedURL(srv.URL)).WatchControllerFeed(ctx, MinWatchInterval)
	if err != nil {
		t.Fatalf("WatchControllerFeed: %v", err)
	}

	select {
	case update, open := <-updates:
		if !open {
			t.Fatal("channel closed before the first delivery")
		}

		if update.Err != nil {
			t.Fatalf("update error = %v", update.Err)
		}

		if update.Value == nil || len(update.Value.Controllers) != 2 {
			t.Fatalf("update = %+v", update)
		}

		if update.FetchedAt.IsZero() {
			t.Error("FetchedAt is zero")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no delivery within 2s")
	}

	if got := calls.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}

	cancel()
	waitForClose(t, updates)
}

func TestWatchControllerFeedDeliversErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	updates, err := NewClient(WithFeedURL(srv.URL)).WatchControllerFeed(ctx, MinWatchInterval)
	if err != nil {
		t.Fatalf("WatchControllerFeed: %v", err)
	}

	select {
	case update, open := <-updates:
		if !open {
			t.Fatal("channel closed before the error delivery")
		}

		if !IsStatus(update.Err, http.StatusBadGateway) {
			t.Fatalf("error = %v, want 502", update.Err)
		}

		if update.Value != nil {
			t.Errorf("value = %+v, want nil on error", update.Value)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no delivery within 2s")
	}

	cancel()
	waitForClose(t, updates)
}

func waitForClose(t *testing.T, updates <-chan FeedUpdate) {
	t.Helper()

	deadline := time.After(2 * time.Second)

	for {
		select {
		case _, open := <-updates:
			if !open {
				return
			}
		case <-deadline:
			t.Fatal("channel was not closed after cancel")
		}
	}
}

func TestGetControllerFeedIfChanged(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if calls.Add(1) == 1 {
			writer.Header().Set("ETag", `"v1"`)
			_, _ = writer.Write([]byte(controllersJSON))

			return
		}

		if request.Header.Get("If-None-Match") != `"v1"` {
			t.Errorf("If-None-Match = %q", request.Header.Get("If-None-Match"))
		}

		writer.WriteHeader(http.StatusNotModified)
	}))
	defer srv.Close()

	client := NewClient(WithFeedURL(srv.URL))
	cache := &FeedCache{}

	feed, changed, err := client.GetControllerFeedIfChanged(context.Background(), cache)
	if err != nil {
		t.Fatalf("first GetControllerFeedIfChanged: %v", err)
	}

	if !changed || feed == nil || len(feed.Controllers) != 2 {
		t.Errorf("first call = %+v, changed = %t", feed, changed)
	}

	if cache.validators.ETag != `"v1"` {
		t.Errorf("cache validators = %+v", cache.validators)
	}

	feed, changed, err = client.GetControllerFeedIfChanged(context.Background(), cache)
	if err != nil {
		t.Fatalf("second GetControllerFeedIfChanged: %v", err)
	}

	if changed || feed != nil {
		t.Errorf("second call = %+v, changed = %t, want unchanged", feed, changed)
	}
}

func TestGetControllerFeedIfChangedErrors(t *testing.T) {
	client := NewClient(WithFeedURL("http://exa\x7fmple.test"))

	_, _, err := client.GetControllerFeedIfChanged(context.Background(), nil)
	if err == nil {
		t.Fatal("want error for an unparsable URL")
	}

	var nilContext context.Context

	_, _, err = client.GetControllerFeedIfChanged(nilContext, nil)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("nil context: error = %v, want ErrInvalidConfig", err)
	}
}

func TestControllerFeedFetcherSkipsRepeatedTimestamp(t *testing.T) {
	// The server always answers 200 with identical content, as a proxy that
	// drops cache validators would.
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		_, _ = writer.Write([]byte(controllersJSON))
	}))
	defer srv.Close()

	fetch := NewClient(WithFeedURL(srv.URL)).controllerFeedFetcher(&FeedCache{})

	feed, changed, err := fetch(context.Background())
	if err != nil || !changed || feed == nil {
		t.Fatalf("first fetch = %+v, changed = %t, err = %v", feed, changed, err)
	}

	feed, changed, err = fetch(context.Background())
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}

	if changed || feed != nil {
		t.Errorf("second fetch = %+v, changed = %t, want skipped duplicate", feed, changed)
	}

	if got := calls.Load(); got != 2 {
		t.Errorf("requests = %d, want 2", got)
	}
}
