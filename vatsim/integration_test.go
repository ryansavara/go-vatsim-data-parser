package vatsim

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"
)

// Live tests hit the real VATSIM APIs and only run with VATSIM_LIVE_TEST=1.
func liveTestClient(t *testing.T) *Client {
	t.Helper()

	if os.Getenv("VATSIM_LIVE_TEST") == "" {
		t.Skip("set VATSIM_LIVE_TEST=1 to run tests against the live VATSIM APIs")
	}

	return NewClient(WithTimeout(60*time.Second), WithRetry(2, time.Second))
}

func TestLiveDataFeed(t *testing.T) {
	client := liveTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	feed, err := client.GetDataFeed(ctx)
	if err != nil {
		t.Fatalf("GetDataFeed: %v", err)
	}

	if feed.General.Version != 3 {
		t.Errorf("version = %d, want 3", feed.General.Version)
	}

	if feed.General.UpdateTimestamp.IsZero() {
		t.Error("update_timestamp is zero")
	}

	if len(feed.Pilots) == 0 || len(feed.Controllers) == 0 || len(feed.Facilities) == 0 {
		t.Fatalf("suspiciously empty feed: %d pilots, %d controllers, %d facilities",
			len(feed.Pilots), len(feed.Controllers), len(feed.Facilities))
	}

	for _, controller := range feed.Controllers {
		if _, ok := feed.FacilityByID(controller.Facility); !ok {
			t.Errorf("controller %s has unknown facility %d", controller.Callsign, controller.Facility)
		}

		if _, ok := feed.RatingByID(controller.Rating); !ok {
			t.Errorf("controller %s has unknown rating %d", controller.Callsign, controller.Rating)
		}
	}

	for _, atis := range feed.ATIS {
		if _, ok := feed.FacilityByID(atis.Facility); !ok {
			t.Errorf("atis %s has unknown facility %d", atis.Callsign, atis.Facility)
		}

		if _, ok := feed.RatingByID(atis.Rating); !ok {
			t.Errorf("atis %s has unknown rating %d", atis.Callsign, atis.Rating)
		}
	}

	for _, pilot := range feed.Pilots {
		if pilot.Callsign == "" || pilot.CID <= 0 {
			t.Errorf("pilot missing identity: %+v", pilot)
		}

		if pilot.Latitude < -90 || pilot.Latitude > 90 || pilot.Longitude < -180 || pilot.Longitude > 180 {
			t.Errorf("pilot %s has out of range position %v,%v", pilot.Callsign, pilot.Latitude, pilot.Longitude)
		}
	}
}

// TestLiveDataFeedSchema fails when the live feed sends a field this library
// does not model, which is the signal that the docs and structs need updating.
func TestLiveDataFeedSchema(t *testing.T) {
	client := liveTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	body, err := client.http.Get(ctx, DefaultDataFeedURL)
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

// TestLiveConditionalFeed checks that the live endpoint honours revalidation: an
// unchanged feed must come back without a body.
func TestLiveConditionalFeed(t *testing.T) {
	client := liveTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	cache := &FeedCache{}

	feed, changed, err := client.GetDataFeedIfChanged(ctx, cache)
	if err != nil {
		t.Fatalf("first GetDataFeedIfChanged: %v", err)
	}

	if !changed || feed == nil {
		t.Fatalf("first call = changed %t, feed %v", changed, feed)
	}

	if cache.validators.ETag == "" && cache.validators.LastModified == "" {
		t.Error("server returned no cache validators")
	}

	feed, changed, err = client.GetDataFeedIfChanged(ctx, cache)
	if err != nil {
		t.Fatalf("second GetDataFeedIfChanged: %v", err)
	}

	if !changed && feed != nil {
		t.Error("unchanged response returned a feed")
	}

	if changed && feed == nil {
		t.Error("changed response returned no feed")
	}
}

func TestLiveSlurperUser(t *testing.T) {
	client := liveTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	feed, err := client.GetDataFeed(ctx)
	if err != nil {
		t.Fatalf("GetDataFeed: %v", err)
	}

	var checked int

	for _, controller := range feed.Controllers {
		user, err := client.GetSlurperUser(ctx, controller.CID)
		if errors.Is(err, ErrUserNotFound) {
			continue // disconnected meanwhile
		}

		if err != nil {
			t.Fatalf("GetSlurperUser(%d): %v", controller.CID, err)
		}

		if user.CID != controller.CID {
			t.Errorf("cid = %d, want %d", user.CID, controller.CID)
		}

		for _, conn := range user.Connections {
			if conn.Callsign == "" {
				t.Errorf("empty callsign for cid %d", user.CID)
			}

			if conn.Position.Latitude < -90 || conn.Position.Latitude > 90 ||
				conn.Position.Longitude < -180 || conn.Position.Longitude > 180 {
				t.Errorf("%s has out of range position %+v", conn.Callsign, conn.Position)
			}
		}

		checked++
		if checked == 5 {
			break
		}
	}

	if checked == 0 {
		t.Skip("no connected controllers to query")
	}
}

func TestLiveSlurperUserNotFound(t *testing.T) {
	client := liveTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err := client.GetSlurperUser(ctx, 1)
	if err != nil && !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("GetSlurperUser(1) = %v, want ErrUserNotFound", err)
	}
}
