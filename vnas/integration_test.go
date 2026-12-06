package vnas

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// TestLiveControllerFeed runs against the real feed when VATSIM_LIVE_TEST=1.
func TestLiveControllerFeed(t *testing.T) {
	if os.Getenv("VATSIM_LIVE_TEST") == "" {
		t.Skip("set VATSIM_LIVE_TEST=1 to run against the live vNAS feed")
	}

	client := NewClient(WithTimeout(60*time.Second), WithRetry(2, time.Second))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	feed, err := client.GetControllerFeed(ctx)
	if err != nil {
		t.Fatalf("GetControllerFeed: %v", err)
	}

	if feed.UpdatedAt.IsZero() {
		t.Error("updatedAt is zero")
	}

	if len(feed.Controllers) == 0 {
		t.Fatal("feed has no controllers")
	}

	for _, controller := range feed.Controllers {
		if !controller.Role.Valid() {
			t.Errorf("unknown role %q for %s", controller.Role, controller.VatsimData.Callsign)
		}

		if !controller.VatsimData.UserRating.Valid() {
			t.Errorf("unknown userRating %q for %s", controller.VatsimData.UserRating, controller.VatsimData.Callsign)
		}

		if !controller.VatsimData.RequestedRating.Valid() {
			t.Errorf("unknown requestedRating %q for %s", controller.VatsimData.RequestedRating, controller.VatsimData.Callsign)
		}

		if !controller.VatsimData.FacilityType.Valid() {
			t.Errorf("unknown facilityType %q for %s", controller.VatsimData.FacilityType, controller.VatsimData.Callsign)
		}

		_, err := controller.VatsimData.ParseCID()
		if err != nil {
			t.Errorf("controller %s: %v", controller.VatsimData.Callsign, err)
		}

		if len(controller.Positions) == 0 {
			t.Errorf("controller %s has no positions", controller.VatsimData.Callsign)
		}

		if _, ok := controller.PrimaryPosition(); !ok {
			t.Errorf("controller %s has no primary position", controller.VatsimData.Callsign)
		}

		for _, position := range controller.Positions {
			if !position.PositionType.Valid() {
				t.Errorf("unknown positionType %q for %s", position.PositionType, position.PositionID)
			}

			if position.Frequency < 118_000_000 || position.Frequency > 137_000_000 {
				if !position.Frequency.IsInactive() {
					t.Errorf("position %s has suspicious frequency %d Hz", position.PositionName, position.Frequency)
				}
			}
		}
	}
}

// TestLiveConditionalFeed checks that the live endpoint honours revalidation.
func TestLiveConditionalFeed(t *testing.T) {
	if os.Getenv("VATSIM_LIVE_TEST") == "" {
		t.Skip("set VATSIM_LIVE_TEST=1 to run against the live vNAS feed")
	}

	client := NewClient(WithTimeout(60 * time.Second))

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	cache := &FeedCache{}

	feed, changed, err := client.GetControllerFeedIfChanged(ctx, cache)
	if err != nil {
		t.Fatalf("first GetControllerFeedIfChanged: %v", err)
	}

	if !changed || feed == nil {
		t.Fatalf("first call = changed %t, feed %v", changed, feed)
	}

	if cache.validators.ETag == "" && cache.validators.LastModified == "" {
		t.Error("server returned no cache validators")
	}

	feed, changed, err = client.GetControllerFeedIfChanged(ctx, cache)
	if err != nil {
		t.Fatalf("second GetControllerFeedIfChanged: %v", err)
	}

	if !changed && feed != nil {
		t.Error("unchanged response returned a feed")
	}

	if changed && feed == nil {
		t.Error("changed response returned no feed")
	}
}

// TestLiveControllerFeedSchema fails when the live feed sends a field this
// library does not model.
func TestLiveControllerFeedSchema(t *testing.T) {
	if os.Getenv("VATSIM_LIVE_TEST") == "" {
		t.Skip("set VATSIM_LIVE_TEST=1 to run against the live vNAS feed")
	}

	client := NewClient(WithTimeout(60 * time.Second))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	body, err := client.http.Get(ctx, LiveFeedURL)
	if err != nil {
		t.Fatalf("fetch feed: %v", err)
	}

	var feed Feed

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()

	err = decoder.Decode(&feed)
	if err != nil {
		t.Fatalf("live feed has fields this library does not model: %v", err)
	}
}
