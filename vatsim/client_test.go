package vatsim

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

var errUnrelated = errors.New("unrelated failure")

func newFeedServer(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()

	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		_, _ = w.Write([]byte(feedJSON))
	}))
	t.Cleanup(srv.Close)

	return srv, &calls
}

func TestGetDataFeed(t *testing.T) {
	srv, calls := newFeedServer(t)

	feed, err := NewClient(WithDataFeedURL(srv.URL)).GetDataFeed(context.Background())
	if err != nil {
		t.Fatalf("GetDataFeed: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}

	if feed.General.Version != 3 || feed.General.ConnectedClients != 2441 || feed.General.UniqueUsers != 2274 {
		t.Errorf("general = %+v", feed.General)
	}

	wantUpdated := time.Date(1980, 1, 1, 0, 0, 3, 95239800, time.UTC)
	if !feed.General.UpdateTimestamp.Equal(wantUpdated) {
		t.Errorf("update_timestamp = %s, want %s", feed.General.UpdateTimestamp, wantUpdated)
	}

	for name, total := range map[string]int{
		"pilots":           len(feed.Pilots),
		"controllers":      len(feed.Controllers),
		"atis":             len(feed.ATIS),
		"servers":          len(feed.Servers),
		"prefiles":         len(feed.Prefiles),
		"facilities":       len(feed.Facilities),
		"ratings":          len(feed.Ratings),
		"pilot_ratings":    len(feed.PilotRatings),
		"military_ratings": len(feed.MilitaryRatings),
	} {
		if total == 0 {
			t.Errorf("%s is empty, fixture should decode it", name)
		}
	}
}

func TestGetDataFeedPilot(t *testing.T) {
	feed := decodeFixture(t)
	pilot := feed.Pilots[0]

	if pilot.CID != testPilotCID || pilot.Callsign != testPilotCallsign || pilot.Server != "GERMANY" {
		t.Errorf("pilot identity = %+v", pilot)
	}

	if pilot.PilotRating != 31 || pilot.MilitaryRating != 0 {
		t.Errorf("pilot ratings = %d/%d", pilot.PilotRating, pilot.MilitaryRating)
	}

	if pilot.Latitude != 51.47 || pilot.Longitude != -0.45 {
		t.Errorf("pilot position = %v,%v", pilot.Latitude, pilot.Longitude)
	}

	if pilot.Altitude != 38197 || pilot.Groundspeed != 450 || pilot.Heading != 234 {
		t.Errorf("pilot motion = %d/%d/%d", pilot.Altitude, pilot.Groundspeed, pilot.Heading)
	}

	if pilot.Transponder != "2000" || pilot.QNHInHg != 30.07 || pilot.QNHInMB != 1018 {
		t.Errorf("pilot transponder/qnh = %q/%v/%v", pilot.Transponder, pilot.QNHInHg, pilot.QNHInMB)
	}

	if pilot.LogonTime.IsZero() || pilot.LastUpdated.IsZero() {
		t.Errorf("pilot times missing")
	}
}

func TestGetDataFeedFlightPlan(t *testing.T) {
	feed := decodeFixture(t)

	if feed.Pilots[0].FlightPlan == nil {
		t.Fatal("flight plan is nil, want decoded")
	}

	plan := feed.Pilots[0].FlightPlan
	if plan.FlightRules != "I" || plan.Aircraft != "B77W/H-SDE1E2E3FGHIJ2J3J4J5M1RWXY/LB1D1" {
		t.Errorf("flight plan = %q/%q", plan.FlightRules, plan.Aircraft)
	}

	if plan.AircraftFAA != "H/B77W/L" || plan.AircraftShort != "B77W" {
		t.Errorf("aircraft types = %q/%q", plan.AircraftFAA, plan.AircraftShort)
	}

	if plan.Departure != "AAAA" || plan.Arrival != "BBBB" || plan.Alternate != "CCCC" {
		t.Errorf("route = %q/%q/%q", plan.Departure, plan.Arrival, plan.Alternate)
	}

	if plan.CruiseTAS != "486" || plan.RequestedAltitude != "38000" {
		t.Errorf("performance = %q/%q", plan.CruiseTAS, plan.RequestedAltitude)
	}

	if plan.DepartureTime != "1450" || plan.EnrouteTime != "0248" || plan.FuelTime != "0417" {
		t.Errorf("times = %q/%q/%q", plan.DepartureTime, plan.EnrouteTime, plan.FuelTime)
	}

	if plan.RevisionID != 2 || plan.AssignedTransponder != "2413" {
		t.Errorf("revision = %d/%q", plan.RevisionID, plan.AssignedTransponder)
	}

	if !strings.Contains(plan.Remarks, "DOF/800101") || !strings.Contains(plan.Route, "FFFF1A") {
		t.Errorf("text = %q / %q", plan.Remarks, plan.Route)
	}

	if feed.Pilots[1].FlightPlan != nil {
		t.Errorf("second pilot flight plan = %+v, want nil", feed.Pilots[1].FlightPlan)
	}
}

func TestGetDataFeedControllersAndATIS(t *testing.T) {
	feed := decodeFixture(t)

	controller := feed.Controllers[0]
	if controller.Callsign != testControllerCallsign || controller.Frequency != "120.600" ||
		controller.Facility != 5 || controller.Rating != 5 {
		t.Errorf("controller = %+v", controller)
	}

	if controller.TextATIS != nil || controller.VisualRange != 150 {
		t.Errorf("controller text_atis/range = %v/%d", controller.TextATIS, controller.VisualRange)
	}

	if feed.Controllers[1].TextATIS[1] != "Runway 09 in use" {
		t.Errorf("controller text_atis = %v", feed.Controllers[1].TextATIS)
	}

	atis := feed.ATIS[0]
	if atis.ATISCode != "P" || len(atis.TextATIS) != 2 || atis.Callsign != testATISCallsign {
		t.Errorf("atis = %+v", atis)
	}
}

func TestGetDataFeedServersAndPrefiles(t *testing.T) {
	feed := decodeFixture(t)

	server := feed.Servers[0]
	if server.Ident != "GERMANY2" || server.ClientsConnectionAllowed != 1 || !server.ClientConnectionsAllowed {
		t.Errorf("server = %+v", server)
	}

	if !feed.Servers[1].IsSweatbox || feed.Servers[1].ClientConnectionsAllowed {
		t.Errorf("sweatbox server = %+v", feed.Servers[1])
	}

	prefile := feed.Prefiles[0]
	if prefile.Callsign != testPrefileCallsign || prefile.FlightPlan.Arrival != "BBBB" {
		t.Errorf("prefile = %+v", prefile)
	}
}

func TestGetDataFeedHTTPError(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusForbidden, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int64

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.WriteHeader(status)
				_, _ = w.Write([]byte("nope"))
			}))
			defer srv.Close()

			feed, err := NewClient(WithDataFeedURL(srv.URL), WithRetry(3, time.Millisecond)).
				GetDataFeed(context.Background())
			if err == nil {
				t.Fatalf("GetDataFeed returned %+v, want error", feed)
			}

			if feed != nil {
				t.Errorf("feed = %+v, want nil on error", feed)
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

func TestGetDataFeedRetries(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) < 3 {
			writer.WriteHeader(http.StatusServiceUnavailable)

			return
		}

		_, _ = writer.Write([]byte(feedJSON))
	}))
	defer srv.Close()

	feed, err := NewClient(WithDataFeedURL(srv.URL), WithRetry(2, time.Millisecond)).
		GetDataFeed(context.Background())
	if err != nil {
		t.Fatalf("GetDataFeed: %v", err)
	}

	if len(feed.Pilots) != 2 {
		t.Errorf("pilots = %d, want 2", len(feed.Pilots))
	}

	if got := calls.Load(); got != 3 {
		t.Errorf("requests = %d, want 3", got)
	}
}

func TestGetDataFeedRetriesExhausted(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	_, err := NewClient(WithDataFeedURL(srv.URL), WithRetry(2, time.Millisecond)).
		GetDataFeed(context.Background())
	if !IsStatus(err, http.StatusTooManyRequests) {
		t.Fatalf("error = %v, want 429", err)
	}

	if got := calls.Load(); got != 3 {
		t.Errorf("requests = %d, want 3", got)
	}
}

func TestGetDataFeedMalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"general":`))
	}))
	defer srv.Close()

	_, err := NewClient(WithDataFeedURL(srv.URL)).GetDataFeed(context.Background())
	if err == nil || !strings.Contains(err.Error(), "decode response") {
		t.Fatalf("error = %v, want a decode error", err)
	}
}

func TestGetDataFeedTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(150 * time.Millisecond)

		_, _ = w.Write([]byte(feedJSON))
	}))
	defer srv.Close()

	start := time.Now()

	_, err := NewClient(WithDataFeedURL(srv.URL), WithTimeout(20*time.Millisecond)).
		GetDataFeed(context.Background())
	if err == nil {
		t.Fatal("GetDataFeed succeeded, want timeout error")
	}

	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("timeout took %s, deadline not applied", elapsed)
	}
}

func TestGetDataFeedContextCancelled(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := NewClient(WithDataFeedURL(srv.URL), WithRetry(3, time.Second)).GetDataFeed(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}

	if got := calls.Load(); got != 0 {
		t.Errorf("requests = %d, want 0", got)
	}
}

func TestGetDataFeedNilContext(t *testing.T) {
	var ctx context.Context

	_, err := NewClient().GetDataFeed(ctx)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("error = %v, want ErrInvalidConfig", err)
	}
}

func TestGetSlurperUserNilContext(t *testing.T) {
	var ctx context.Context

	_, err := NewClient().GetSlurperUser(ctx, 1234567)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("error = %v, want ErrInvalidConfig", err)
	}
}

func TestClientUsesSuppliedHTTPClient(t *testing.T) {
	srv, _ := newFeedServer(t)

	custom := &http.Client{Timeout: 5 * time.Second}

	client := NewClient(WithDataFeedURL(srv.URL), WithHTTPClient(custom))
	if client.http.HTTP != custom {
		t.Fatal("custom http.Client was not installed")
	}

	_, err := client.GetDataFeed(context.Background())
	if err != nil {
		t.Fatalf("GetDataFeed: %v", err)
	}
}

func TestDefaultURLs(t *testing.T) {
	if DefaultDataFeedURL != "https://data.vatsim.net/v3/vatsim-data.json" {
		t.Errorf("DefaultDataFeedURL = %q", DefaultDataFeedURL)
	}

	if DefaultSlurperURL != "https://slurper.vatsim.net" {
		t.Errorf("DefaultSlurperURL = %q", DefaultSlurperURL)
	}

	client := NewClient(WithDataFeedURL(""), WithSlurperURL(""))
	if client.dataFeedURL != DefaultDataFeedURL || client.slurperURL != DefaultSlurperURL {
		t.Fatalf("empty options changed defaults: %q %q", client.dataFeedURL, client.slurperURL)
	}
}

func TestGetSlurperUser(t *testing.T) {
	var gotPath, gotCID string

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotCID = r.URL.Query().Get("cid")
		_, _ = writer.Write([]byte(slurperATCCSV))
	}))
	defer srv.Close()

	user, err := NewClient(WithSlurperURL(srv.URL)).GetSlurperUser(context.Background(), testControllerCID)
	if err != nil {
		t.Fatalf("GetSlurperUser: %v", err)
	}

	if gotPath != "/users/info" || gotCID != "100003" {
		t.Errorf("request = %s?cid=%s", gotPath, gotCID)
	}

	if user.CID != testControllerCID || len(user.Connections) != 3 {
		t.Fatalf("user = %d with %d connections", user.CID, len(user.Connections))
	}

	primary, found := user.Primary()
	if !found || primary.Callsign != testControllerCallsign || primary.Frequency != 120.6 ||
		primary.VisualRange != 150 {
		t.Errorf("primary = %+v, %v", primary, found)
	}

	if !primary.FacilityType.IsATC() || primary.IsATIS() {
		t.Errorf("facility type = %q", primary.FacilityType)
	}

	if primary.Position.Latitude != 51.1 || primary.Position.Longitude != 0.1 {
		t.Errorf("position = %+v", primary.Position)
	}

	if len(primary.SecondaryPositions) != 0 {
		t.Errorf("secondary positions = %v, want none", primary.SecondaryPositions)
	}

	if len(user.ATC()) != 3 {
		t.Errorf("ATC() = %d connections", len(user.ATC()))
	}

	if !user.Connections[1].IsATIS() {
		t.Errorf("%q should be detected as ATIS", user.Connections[1].Callsign)
	}
}

func TestGetSlurperUserPilot(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(slurperPilotCSV))
	}))
	defer srv.Close()

	user, err := NewClient(WithSlurperURL(srv.URL)).GetSlurperUser(context.Background(), testPilotCID)
	if err != nil {
		t.Fatalf("GetSlurperUser: %v", err)
	}

	conn := user.Connections[0]
	if !conn.FacilityType.IsPilot() || conn.Frequency != 0 || conn.VisualRange != 0 {
		t.Errorf("pilot connection = %+v", conn)
	}

	if conn.Position.Latitude != 51.4 || conn.Position.Longitude != -0.4 {
		t.Errorf("position = %+v", conn.Position)
	}
}

func TestGetSlurperUserNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	defer srv.Close()

	user, err := NewClient(WithSlurperURL(srv.URL)).GetSlurperUser(context.Background(), 1)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("error = %v, want ErrUserNotFound", err)
	}

	if user != nil {
		t.Errorf("user = %+v, want nil", user)
	}
}

func TestGetSlurperUserInvalidCID(t *testing.T) {
	client := NewClient()

	for _, cid := range []int{0, -1} {
		_, err := client.GetSlurperUser(context.Background(), cid)
		if !errors.Is(err, ErrInvalidValue) {
			t.Errorf("cid %d: error = %v, want ErrInvalidValue", cid, err)
		}
	}
}

func TestGetSlurperUserHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("slurper exploded"))
	}))
	defer srv.Close()

	_, err := NewClient(WithSlurperURL(srv.URL)).GetSlurperUser(context.Background(), testControllerCID)
	if !IsStatus(err, http.StatusInternalServerError) {
		t.Fatalf("error = %v, want 500", err)
	}

	if !strings.Contains(err.Error(), "slurper exploded") {
		t.Errorf("error %q lost the body", err)
	}
}

func TestGetSlurperURLTrailingSlash(t *testing.T) {
	var gotPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(slurperATCCSV))
	}))
	defer srv.Close()

	_, err := NewClient(WithSlurperURL(srv.URL+"/")).GetSlurperUser(context.Background(), testControllerCID)
	if err != nil {
		t.Fatalf("GetSlurperUser: %v", err)
	}

	if gotPath != "/users/info" {
		t.Errorf("path = %q, want /users/info", gotPath)
	}
}

func TestGetSlurperUserBadBaseURL(t *testing.T) {
	client := NewClient(WithSlurperURL("http://exa\x7fmple.test"))

	_, err := client.GetSlurperUser(context.Background(), testControllerCID)
	if err == nil {
		t.Fatal("want error for an unparsable base URL")
	}
}

func TestIsStatus(t *testing.T) {
	if IsStatus(errUnrelated) {
		t.Error("IsStatus must ignore unrelated errors")
	}

	if !IsStatus(&HTTPError{StatusCode: 500}) {
		t.Error("IsStatus must accept a status error")
	}

	if !IsStatus(&HTTPError{StatusCode: 404}, 400, 404) {
		t.Error("IsStatus must match one of the codes")
	}

	if IsStatus(&HTTPError{StatusCode: 404}, 400, 500) {
		t.Error("IsStatus matched a code it should not")
	}

	if !errors.Is(&HTTPError{StatusCode: 500}, ErrStatus) {
		t.Error("HTTPError must wrap ErrStatus")
	}
}
