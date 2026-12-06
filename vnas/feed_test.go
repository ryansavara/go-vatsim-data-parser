package vnas

import (
	"encoding/json"
	"testing"
)

func decodeFixture(t *testing.T) *Feed {
	t.Helper()

	var feed Feed

	err := json.Unmarshal([]byte(controllersJSON), &feed)
	if err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	return &feed
}

func TestFeedLookups(t *testing.T) {
	feed := decodeFixture(t)

	controller, found := feed.ControllerByCID(testCenterCID)
	if !found || controller.VatsimData.Callsign != testCenterCallsign {
		t.Errorf("ControllerByCID = %+v, %v", controller, found)
	}

	if _, found := feed.ControllerByCID("1"); found {
		t.Error("ControllerByCID found a missing cid")
	}

	controller, found = feed.ControllerByCallsign("tst_35_ctr")
	if !found || controller.ArtccID != testArtccID {
		t.Errorf("ControllerByCallsign = %+v, %v", controller, found)
	}

	if _, found := feed.ControllerByCallsign("NOPE"); found {
		t.Error("ControllerByCallsign found a missing callsign")
	}

	if got := feed.ControllersByArtcc("zau"); len(got) != 1 {
		t.Errorf("ControllersByArtcc = %d controllers, want 1", len(got))
	}

	if got := feed.ControllersByArtcc("NOPE"); len(got) != 0 {
		t.Errorf("ControllersByArtcc(NOPE) = %d controllers, want 0", len(got))
	}

	empty := &Feed{}
	if _, found := empty.ControllerByCID("1"); found {
		t.Error("empty feed found a controller")
	}

	if _, found := empty.ControllerByCallsign("X"); found {
		t.Error("empty feed found a callsign")
	}

	if got := empty.ControllersByArtcc(testArtccID); got != nil {
		t.Errorf("ControllersByArtcc = %+v, want nil", got)
	}
}

func TestControllerPositions(t *testing.T) {
	feed := decodeFixture(t)
	controller := feed.Controllers[0]

	position, found := controller.PositionByID("01GFQD1G8PJA3ZYYT08CTKA5Y5")
	if !found || position.PositionName != "East Feeder (Combined)" {
		t.Errorf("PositionByID = %+v, %v", position, found)
	}

	if _, found := controller.PositionByID("missing"); found {
		t.Error("PositionByID found a missing position")
	}

	primary, found := controller.PrimaryPosition()
	if !found || primary.PositionName != "35 BEARZ" {
		t.Errorf("PrimaryPosition = %+v, %v", primary, found)
	}

	// Fall back to PrimaryPositionID when no position is flagged primary.
	fallback := Controller{
		PrimaryPositionID: "b",
		Positions:         []Position{{PositionID: "a"}, {PositionID: "b", PositionName: "second"}},
	}
	if primary, found := fallback.PrimaryPosition(); !found || primary.PositionName != "second" {
		t.Errorf("PrimaryPosition fallback = %+v, %v", primary, found)
	}

	if _, found := (&Controller{}).PrimaryPosition(); found {
		t.Error("empty controller PrimaryPosition = true")
	}
}

func TestFrequency(t *testing.T) {
	tests := []struct {
		freq     Frequency
		mhz      float64
		str      string
		inactive bool
	}{
		{134875000, 134.875, "134.875", false},
		{118000000, 118, "118.000", false},
		{120750000, 120.75, "120.750", false},
		{InactiveFrequency, 199.998, "199.998", true},
		{0, 0, "0.000", true},
	}

	for _, testCase := range tests {
		if got := testCase.freq.MHz(); got != testCase.mhz {
			t.Errorf("%d MHz() = %v, want %v", testCase.freq, got, testCase.mhz)
		}

		if got := testCase.freq.String(); got != testCase.str {
			t.Errorf("%d String() = %q, want %q", testCase.freq, got, testCase.str)
		}

		if got := testCase.freq.IsInactive(); got != testCase.inactive {
			t.Errorf("%d IsInactive() = %t, want %t", testCase.freq, got, testCase.inactive)
		}
	}
}

func TestEnums(t *testing.T) {
	positionTypes := map[PositionType]bool{
		PositionTypeARTCC: true, PositionTypeTRACON: true, PositionTypeATCT: true,
		PositionType("artcc"): false, PositionType(""): false,
	}
	for value, want := range positionTypes {
		if got := value.Valid(); got != want {
			t.Errorf("PositionType(%q).Valid() = %t, want %t", value, got, want)
		}
	}

	roles := map[Role]bool{
		RoleObserver: true, RoleController: true, RoleStudent: true, RoleInstructor: true,
		Role("student"): false, Role(""): false,
	}
	for value, want := range roles {
		if got := value.Valid(); got != want {
			t.Errorf("Role(%q).Valid() = %t, want %t", value, got, want)
		}
	}

	ratings := map[UserRating]bool{
		UserRatingObserver: true, UserRatingStudent1: true, UserRatingStudent2: true,
		UserRatingStudent3: true, UserRatingController1: true, UserRatingController2: true,
		UserRatingController3: true, UserRatingInstructor1: true, UserRatingInstructor2: true,
		UserRatingInstructor3: true, UserRatingSupervisor: true, UserRatingAdministrator: true,
		UserRating("C1"): false, UserRating(""): false,
	}
	for value, want := range ratings {
		if got := value.Valid(); got != want {
			t.Errorf("UserRating(%q).Valid() = %t, want %t", value, got, want)
		}
	}

	facilities := map[VatsimFacilityType]bool{
		VatsimFacilityObserver: true, VatsimFacilityFlightServiceStation: true,
		VatsimFacilityClearanceDelivery: true, VatsimFacilityGround: true,
		VatsimFacilityTower: true, VatsimFacilityApproachDeparture: true,
		VatsimFacilityCenter: true, VatsimFacilityType("CTR"): false,
		VatsimFacilityType(""): false,
	}
	for value, want := range facilities {
		if got := value.Valid(); got != want {
			t.Errorf("VatsimFacilityType(%q).Valid() = %t, want %t", value, got, want)
		}
	}
}

func TestParseCID(t *testing.T) {
	cid, err := (VatsimData{CID: testCenterCID}).ParseCID()
	if err != nil || cid != 1234567 {
		t.Errorf("ParseCID = %d, %v", cid, err)
	}

	_, err = (VatsimData{CID: "abc"}).ParseCID()
	if err == nil {
		t.Error("ParseCID accepted a non-numeric cid")
	}

	_, err = (VatsimData{}).ParseCID()
	if err == nil {
		t.Error("ParseCID accepted an empty cid")
	}
}

func TestFeedEmptyObject(t *testing.T) {
	var feed Feed

	err := json.Unmarshal([]byte(`{}`), &feed)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if feed.Controllers != nil {
		t.Error("empty object should leave controllers nil")
	}
}
