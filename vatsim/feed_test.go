package vatsim

import (
	"encoding/json"
	"testing"
)

func decodeFixture(t *testing.T) *Feed {
	t.Helper()

	var feed Feed

	err := json.Unmarshal([]byte(feedJSON), &feed)
	if err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	return &feed
}

func TestFeedLookups(t *testing.T) {
	feed := decodeFixture(t)

	pilot, found := feed.PilotByCallsign("tst100")
	if !found || pilot.CID != testPilotCID {
		t.Errorf("PilotByCallsign = %+v, %v", pilot, found)
	}

	if _, found := feed.PilotByCallsign("NOPE"); found {
		t.Error("PilotByCallsign found a missing callsign")
	}

	controllers := feed.ControllersByCallsign("tst_twr")
	if len(controllers) != 1 || controllers[0].CID != 100004 {
		t.Errorf("ControllersByCallsign = %+v", controllers)
	}

	if got := feed.ControllersByCallsign("NOPE"); len(got) != 0 {
		t.Errorf("ControllersByCallsign(NOPE) = %+v", got)
	}

	atis, found := feed.ATISByCallsign(testATISCallsign)
	if !found || atis.ATISCode != "P" {
		t.Errorf("ATISByCallsign = %+v, %v", atis, found)
	}

	if _, found := feed.ATISByCallsign("NOPE_ATIS"); found {
		t.Error("ATISByCallsign found a missing callsign")
	}

	prefiles := feed.PrefilesByCallsign("tst300")
	if len(prefiles) != 1 || prefiles[0].FlightPlan.Departure != "AAAA" {
		t.Errorf("PrefilesByCallsign = %+v", prefiles)
	}

	if got := feed.PrefilesByCallsign("NOPE"); len(got) != 0 {
		t.Errorf("PrefilesByCallsign(NOPE) = %+v", got)
	}
}

func TestFeedLookupTables(t *testing.T) {
	feed := decodeFixture(t)

	facility, found := feed.FacilityByID(4)
	if !found || facility.Short != "TWR" || facility.Long != "Tower" {
		t.Errorf("FacilityByID = %+v, %v", facility, found)
	}

	if _, found := feed.FacilityByID(99); found {
		t.Error("FacilityByID found a missing facility")
	}

	rating, found := feed.RatingByID(5)
	if !found || rating.Short != "C1" || rating.Long != "Enroute Controller" {
		t.Errorf("RatingByID = %+v, %v", rating, found)
	}

	inactive, found := feed.RatingByID(-1)
	if !found || inactive.Short != "INAC" {
		t.Errorf("RatingByID(-1) = %+v, %v", inactive, found)
	}

	if _, found := feed.RatingByID(99); found {
		t.Error("RatingByID found a missing rating")
	}

	pilotRating, found := feed.PilotRatingByID(31)
	if !found || pilotRating.ShortName != "FI" || pilotRating.LongName != "Flight Instructor" {
		t.Errorf("PilotRatingByID = %+v, %v", pilotRating, found)
	}

	if _, found := feed.PilotRatingByID(99); found {
		t.Error("PilotRatingByID found a missing rating")
	}

	militaryRating, found := feed.MilitaryRatingByID(7)
	if !found || militaryRating.ShortName != "M3" || militaryRating.LongName != "Military Multi-Engine Rating" {
		t.Errorf("MilitaryRatingByID = %+v, %v", militaryRating, found)
	}

	if _, found := feed.MilitaryRatingByID(99); found {
		t.Error("MilitaryRatingByID found a missing rating")
	}
}

func TestRatingLookupsAreExactIDs(t *testing.T) {
	feed := decodeFixture(t)

	for _, id := range []int{2, 4, 5, 16, 32} {
		if _, found := feed.PilotRatingByID(id); found {
			t.Errorf("PilotRatingByID(%d) resolved; ratings are IDs, not masks", id)
		}

		if _, found := feed.MilitaryRatingByID(id); found {
			t.Errorf("MilitaryRatingByID(%d) resolved; ratings are IDs, not masks", id)
		}
	}

	pilotRatings := map[int]string{0: "NEW", 1: "PPL", 3: "IR", 7: "CMEL", 15: "ATPL", 31: "FI", 63: "FE"}

	for id, want := range pilotRatings {
		rating, found := feed.PilotRatingByID(id)
		if !found || rating.ShortName != want {
			t.Errorf("PilotRatingByID(%d) = %+v, %v, want %q", id, rating, found, want)
		}
	}

	militaryRatings := map[int]string{0: "M0", 1: "M1", 3: "M2", 7: "M3", 15: "M4"}

	for id, want := range militaryRatings {
		rating, found := feed.MilitaryRatingByID(id)
		if !found || rating.ShortName != want {
			t.Errorf("MilitaryRatingByID(%d) = %+v, %v, want %q", id, rating, found, want)
		}
	}
}

func TestFeedLookupsOnEmptyFeed(t *testing.T) {
	feed := &Feed{}
	if _, found := feed.PilotByCallsign("X"); found {
		t.Error("empty feed found a pilot")
	}

	if _, found := feed.ATISByCallsign("X"); found {
		t.Error("empty feed found an atis")
	}

	if got := feed.ControllersByCallsign("X"); got != nil {
		t.Errorf("ControllersByCallsign = %+v, want nil", got)
	}

	if got := feed.PrefilesByCallsign("X"); got != nil {
		t.Errorf("PrefilesByCallsign = %+v, want nil", got)
	}

	if _, found := feed.FacilityByID(0); found {
		t.Error("empty feed found a facility")
	}

	if _, found := feed.RatingByID(0); found {
		t.Error("empty feed found a rating")
	}
}

func TestFeedEmptyObject(t *testing.T) {
	var feed Feed

	err := json.Unmarshal([]byte(`{}`), &feed)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if feed.Pilots != nil || feed.Controllers != nil {
		t.Error("empty object should leave slices nil")
	}
}
