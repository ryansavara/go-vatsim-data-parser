package vnas

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newFeedServer(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()

	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		_, _ = w.Write([]byte(controllersJSON))
	}))
	t.Cleanup(srv.Close)

	return srv, &calls
}

func TestGetControllerFeed(t *testing.T) {
	srv, calls := newFeedServer(t)

	feed, err := NewClient(WithFeedURL(srv.URL)).GetControllerFeed(context.Background())
	if err != nil {
		t.Fatalf("GetControllerFeed: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}

	wantUpdated := time.Date(1980, 1, 1, 0, 0, 17, 552463600, time.UTC)
	if !feed.UpdatedAt.Equal(wantUpdated) {
		t.Errorf("updatedAt = %s, want %s", feed.UpdatedAt, wantUpdated)
	}

	if len(feed.Controllers) != 2 {
		t.Fatalf("controllers = %d, want 2", len(feed.Controllers))
	}

	controller := feed.Controllers[0]
	if controller.ArtccID != testArtccID || controller.PrimaryFacilityID != testArtccID {
		t.Errorf("artcc/facility = %q/%q", controller.ArtccID, controller.PrimaryFacilityID)
	}

	if controller.PrimaryPositionID != "01GFKW5Z2GC4E5AR5R8X990Q18" || controller.Role != RoleStudent {
		t.Errorf("controller = %+v", controller)
	}

	if !controller.IsActive || controller.IsObserver || controller.LoginTime.IsZero() {
		t.Errorf("flags/times = %t/%t/%s", controller.IsActive, controller.IsObserver, controller.LoginTime)
	}
}

func TestGetControllerFeedVatsimData(t *testing.T) {
	feed := decodeFixture(t)
	data := feed.Controllers[0].VatsimData

	if data.CID != testCenterCID || data.Callsign != testCenterCallsign {
		t.Errorf("vatsim identity = %+v", data)
	}

	cid, err := data.ParseCID()
	if err != nil || cid != 1234567 {
		t.Errorf("ParseCID() = %d, %v", cid, err)
	}

	if !strings.Contains(data.ControllerInfo, "OTS in Progress") {
		t.Errorf("controllerInfo = %q", data.ControllerInfo)
	}

	if data.UserRating != UserRatingStudent3 || data.RequestedRating != UserRatingStudent3 {
		t.Errorf("ratings = %q/%q", data.UserRating, data.RequestedRating)
	}

	if data.FacilityType != VatsimFacilityCenter {
		t.Errorf("facilityType = %q", data.FacilityType)
	}

	if got := data.PrimaryFrequency.String(); got != "134.875" {
		t.Errorf("primaryFrequency = %q", got)
	}
}

func TestGetControllerFeedPositions(t *testing.T) {
	feed := decodeFixture(t)
	positions := feed.Controllers[0].Positions

	if len(positions) != 2 {
		t.Fatalf("positions = %d, want 2", len(positions))
	}

	primary := positions[0]
	if primary.FacilityID != testArtccID || primary.FacilityName != "Chicago ARTCC" {
		t.Errorf("facility = %q/%q", primary.FacilityID, primary.FacilityName)
	}

	if primary.PositionName != "35 BEARZ" || primary.PositionType != PositionTypeARTCC {
		t.Errorf("position = %q/%q", primary.PositionName, primary.PositionType)
	}

	if primary.PositionShortName != nil {
		t.Errorf("positionShortName = %v, want nil when absent", *primary.PositionShortName)
	}

	if primary.DefaultCallsign != testCenterCallsign || primary.RadioName != "Chicago Center" {
		t.Errorf("callsign/radio = %q/%q", primary.DefaultCallsign, primary.RadioName)
	}

	if primary.Frequency != 134875000 || primary.Frequency.MHz() != 134.875 {
		t.Errorf("frequency = %d", primary.Frequency)
	}

	if !primary.IsPrimary || !primary.IsActive {
		t.Errorf("primary flags = %t/%t", primary.IsPrimary, primary.IsActive)
	}

	if primary.EramData == nil || primary.EramData.SectorID != "35" {
		t.Errorf("eramData = %+v", primary.EramData)
	}

	if primary.StarsData != nil {
		t.Errorf("starsData = %+v, want nil", primary.StarsData)
	}

	secondary := positions[1]
	if secondary.PositionType != PositionTypeTRACON {
		t.Errorf("positionType = %q", secondary.PositionType)
	}

	if secondary.PositionShortName == nil || *secondary.PositionShortName != "E FEED" {
		t.Errorf("positionShortName = %v", secondary.PositionShortName)
	}

	if secondary.EramData != nil {
		t.Errorf("eramData = %+v, want nil", secondary.EramData)
	}

	if secondary.StarsData == nil {
		t.Fatal("starsData is nil, want decoded")
	}

	if secondary.StarsData.Subset != 1 || secondary.StarsData.SectorID != "E" {
		t.Errorf("starsData = %+v", secondary.StarsData)
	}

	if secondary.StarsData.AreaID != "01GFQCE9B6A43RSN6V44YVEW6D" {
		t.Errorf("areaId = %q", secondary.StarsData.AreaID)
	}

	if len(secondary.StarsData.AssumedTCPs) != 3 || secondary.StarsData.AssumedTCPs[2] != "1M" {
		t.Errorf("assumedTcps = %v", secondary.StarsData.AssumedTCPs)
	}
}

func TestGetControllerFeedObserver(t *testing.T) {
	feed := decodeFixture(t)
	observer := feed.Controllers[1]

	if observer.Role != RoleObserver || !observer.IsObserver || observer.IsActive {
		t.Errorf("observer = %+v", observer)
	}

	if !observer.VatsimData.PrimaryFrequency.IsInactive() {
		t.Errorf("inactive primaryFrequency = %d", observer.VatsimData.PrimaryFrequency)
	}

	if observer.VatsimData.RequestedRating != UserRatingObserver {
		t.Errorf("requestedRating = %q", observer.VatsimData.RequestedRating)
	}

	if observer.Positions[0].EramData != nil || observer.Positions[0].StarsData != nil {
		t.Error("observer position should have nil sector data")
	}
}

func TestDefaultFeedURL(t *testing.T) {
	if LiveFeedURL != "https://live.env.vnas.vatsim.net/data-feed/controllers.json" {
		t.Errorf("LiveFeedURL = %q", LiveFeedURL)
	}

	if got := NewClient().feedURL; got != LiveFeedURL {
		t.Errorf("default feed URL = %q", got)
	}

	if got := NewClient(WithFeedURL("")).feedURL; got != LiveFeedURL {
		t.Errorf("empty override changed default to %q", got)
	}
}

func TestFeedURLConstants(t *testing.T) {
	want := map[string]string{
		"live":      "https://live.env.vnas.vatsim.net/data-feed/controllers.json",
		"sweatbox1": "https://sweatbox1.env.vnas.vatsim.net/data-feed/controllers.json",
		"sweatbox2": "https://sweatbox2.env.vnas.vatsim.net/data-feed/controllers.json",
		"test":      "https://test.virtualnas.net/data-feed/controllers.json",
	}
	got := map[string]string{
		"live":      LiveFeedURL,
		"sweatbox1": Sweatbox1FeedURL,
		"sweatbox2": Sweatbox2FeedURL,
		"test":      TestFeedURL,
	}

	for environment, url := range want {
		if got[environment] != url {
			t.Errorf("%s URL = %q, want %q", environment, got[environment], url)
		}
	}
}

func TestGetControllerFeedHTTPError(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int64

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.WriteHeader(status)
				_, _ = w.Write([]byte("nope"))
			}))
			defer srv.Close()

			feed, err := NewClient(WithFeedURL(srv.URL), WithRetry(3, time.Millisecond)).
				GetControllerFeed(context.Background())
			if err == nil {
				t.Fatalf("GetControllerFeed returned %+v, want error", feed)
			}

			if feed != nil {
				t.Errorf("feed = %+v, want nil", feed)
			}

			if !IsStatus(err, status) {
				t.Errorf("IsStatus(%v, %d) = false", err, status)
			}

			if got := calls.Load(); got != 1 {
				t.Errorf("requests = %d, want 1 (no retry)", got)
			}

			httpErr, ok := errors.AsType[*HTTPError](err)
			if !ok {
				t.Fatalf("error %v does not wrap *HTTPError", err)
			}

			if !strings.Contains(httpErr.Error(), "nope") {
				t.Errorf("message %q lost the body", httpErr.Error())
			}
		})
	}
}

func TestGetControllerFeedRetries(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) < 3 {
			writer.WriteHeader(http.StatusBadGateway)

			return
		}

		_, _ = writer.Write([]byte(controllersJSON))
	}))
	defer srv.Close()

	feed, err := NewClient(WithFeedURL(srv.URL), WithRetry(2, time.Millisecond)).
		GetControllerFeed(context.Background())
	if err != nil {
		t.Fatalf("GetControllerFeed: %v", err)
	}

	if len(feed.Controllers) != 2 {
		t.Errorf("controllers = %d, want 2", len(feed.Controllers))
	}

	if got := calls.Load(); got != 3 {
		t.Errorf("requests = %d, want 3", got)
	}
}

func TestGetControllerFeedMalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("not json"))
	}))
	defer srv.Close()

	_, err := NewClient(WithFeedURL(srv.URL)).GetControllerFeed(context.Background())
	if err == nil || !strings.Contains(err.Error(), "decode response") {
		t.Fatalf("error = %v, want a decode error", err)
	}
}

func TestGetControllerFeedTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)

		_, _ = w.Write([]byte(controllersJSON))
	}))
	defer srv.Close()

	start := time.Now()

	_, err := NewClient(WithFeedURL(srv.URL), WithTimeout(20*time.Millisecond)).
		GetControllerFeed(context.Background())
	if err == nil {
		t.Fatal("want timeout error")
	}

	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("timeout took %s", elapsed)
	}
}

func TestGetControllerFeedContextCancelled(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := NewClient(WithFeedURL(srv.URL), WithRetry(5, time.Second)).GetControllerFeed(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}

	if got := calls.Load(); got != 0 {
		t.Errorf("requests = %d, want 0", got)
	}
}

func TestGetControllerFeedNilContext(t *testing.T) {
	var ctx context.Context

	_, err := NewClient().GetControllerFeed(ctx)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("error = %v, want ErrInvalidConfig", err)
	}
}

func TestClientUsesSuppliedHTTPClient(t *testing.T) {
	srv, _ := newFeedServer(t)

	custom := &http.Client{Timeout: 5 * time.Second}

	client := NewClient(WithFeedURL(srv.URL), WithHTTPClient(custom))
	if client.http.HTTP != custom {
		t.Fatal("custom http.Client was not installed")
	}

	_, err := client.GetControllerFeed(context.Background())
	if err != nil {
		t.Fatalf("GetControllerFeed: %v", err)
	}

	client = NewClient(WithFeedURL(srv.URL), WithHTTPClient(nil))

	_, err = client.GetControllerFeed(context.Background())
	if err != nil {
		t.Fatalf("GetControllerFeed with nil override: %v", err)
	}
}
