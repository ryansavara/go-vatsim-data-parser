package vnas

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetControllerFeedUnknownFields(t *testing.T) {
	const body = `{
		"future_top_level": 1,
		"updatedAt": "1980-01-01T00:00:00Z",
		"controllers": [{
			"artccId": "ZAU",
			"primaryPositionId": "p1",
			"future_controller": {"x": true},
			"positions": [{"positionId": "p1", "positionType": "Artcc", "future_position": [1]}],
			"vatsimData": {"cid": "1234567", "callsign": "TST_35_CTR", "future_vatsim": null}
		}]
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	feed, err := NewClient(WithFeedURL(srv.URL)).GetControllerFeed(context.Background())
	if err != nil {
		t.Fatalf("GetControllerFeed: %v", err)
	}

	if len(feed.Controllers) != 1 {
		t.Fatalf("controllers = %d, want 1", len(feed.Controllers))
	}

	c := feed.Controllers[0]
	if c.ArtccID != testArtccID || c.VatsimData.Callsign != testCenterCallsign {
		t.Errorf("controller = %+v", c)
	}

	if pos, ok := c.PrimaryPosition(); !ok || pos.PositionID != "p1" {
		t.Errorf("PrimaryPosition = %+v, %v", pos, ok)
	}
}

func TestGetControllerFeedNullControllers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"updatedAt":"1980-01-01T00:00:00Z","controllers":null}`))
	}))
	defer srv.Close()

	feed, err := NewClient(WithFeedURL(srv.URL)).GetControllerFeed(context.Background())
	if err != nil {
		t.Fatalf("GetControllerFeed: %v", err)
	}

	if feed.Controllers != nil {
		t.Errorf("controllers = %+v, want nil", feed.Controllers)
	}

	if got := feed.ControllersByArtcc("ZAU"); got != nil {
		t.Errorf("ControllersByArtcc = %+v", got)
	}
}

func TestGetControllerFeedMalformedTimestamp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"updatedAt":"yesterday"}`))
	}))
	defer srv.Close()

	_, err := NewClient(WithFeedURL(srv.URL)).GetControllerFeed(context.Background())
	if err == nil || !strings.Contains(err.Error(), "decode response") {
		t.Fatalf("error = %v, want a decode error", err)
	}
}
