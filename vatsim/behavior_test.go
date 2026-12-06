package vatsim

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestClientConcurrentUse(t *testing.T) {
	srv, _ := newFeedServer(t)
	client := NewClient(WithDataFeedURL(srv.URL))

	const goroutines = 32

	var waitGroup sync.WaitGroup
	waitGroup.Add(goroutines)

	for range goroutines {
		go func() {
			defer waitGroup.Done()

			feed, err := client.GetDataFeed(context.Background())
			if err != nil {
				t.Errorf("GetDataFeed: %v", err)
				return
			}

			if len(feed.Pilots) != 2 {
				t.Errorf("pilots = %d, want 2", len(feed.Pilots))
			}

			if _, ok := feed.PilotByCallsign("TST100"); !ok {
				t.Error("pilot lookup failed on a shared feed")
			}
		}()
	}

	waitGroup.Wait()
}

func TestGetDataFeedNullCollections(t *testing.T) {
	const body = `{"general":{},"pilots":null,"controllers":[],"atis":null,` +
		`"servers":null,"prefiles":[],"facilities":null,"ratings":[],` +
		`"pilot_ratings":null,"military_ratings":[]}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	feed, err := NewClient(WithDataFeedURL(srv.URL)).GetDataFeed(context.Background())
	if err != nil {
		t.Fatalf("GetDataFeed: %v", err)
	}

	if feed.Pilots != nil || feed.ATIS != nil || feed.Servers != nil || feed.Facilities != nil {
		t.Errorf("null collections should decode to nil: %+v", feed)
	}

	if feed.Controllers == nil || feed.Prefiles == nil || feed.Ratings == nil {
		t.Errorf("empty collections should decode to empty slices: %+v", feed)
	}

	if _, ok := feed.PilotByCallsign("TST100"); ok {
		t.Error("lookup on an empty feed found a pilot")
	}

	if _, ok := feed.FacilityByID(4); ok {
		t.Error("lookup on an empty feed found a facility")
	}
}

func TestGetDataFeedUnknownFields(t *testing.T) {
	// Unknown fields must be ignored so a new API field cannot break callers.
	const body = `{
		"future_top_level": {"a": 1},
		"general": {"version": 3, "future_general": true},
		"pilots": [{"cid": 1234567, "callsign": "TST100", "future_pilot": [1,2,3]}],
		"facilities": [{"id": 4, "short": "TWR", "long": "Tower", "future": null}]
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	feed, err := NewClient(WithDataFeedURL(srv.URL)).GetDataFeed(context.Background())
	if err != nil {
		t.Fatalf("GetDataFeed: %v", err)
	}

	if feed.General.Version != 3 {
		t.Errorf("version = %d", feed.General.Version)
	}

	pilot, ok := feed.PilotByCallsign("TST100")
	if !ok || pilot.CID != 1234567 {
		t.Errorf("pilot = %+v, %v", pilot, ok)
	}

	if facility, ok := feed.FacilityByID(4); !ok || facility.Long != "Tower" {
		t.Errorf("facility = %+v, %v", facility, ok)
	}
}

func TestGetDataFeedMalformedTimestamp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"general":{"update_timestamp":"not-a-timestamp"}}`))
	}))
	defer srv.Close()

	_, err := NewClient(WithDataFeedURL(srv.URL)).GetDataFeed(context.Background())
	if err == nil {
		t.Fatal("want a decode error for a malformed timestamp")
	}
	// encoding/json reports the offending value and layout, not the field name.
	if !strings.Contains(err.Error(), "decode response") || !strings.Contains(err.Error(), "parsing time") {
		t.Errorf("error %q is not diagnostic", err)
	}
}

func TestFeedJSONRoundTripStability(t *testing.T) {
	// The fixture must stay valid JSON with every documented top-level key.
	var raw map[string]json.RawMessage

	err := json.Unmarshal([]byte(feedJSON), &raw)
	if err != nil {
		t.Fatalf("fixture is not valid JSON: %v", err)
	}

	for _, key := range []string{
		"general", "pilots", "controllers", "atis", "servers", "prefiles",
		"facilities", "ratings", "pilot_ratings", "military_ratings",
	} {
		if _, ok := raw[key]; !ok {
			t.Errorf("fixture is missing %q", key)
		}
	}
}
