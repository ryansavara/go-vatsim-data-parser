package vatsim

import (
	"encoding/json"
	"math"
	"testing"
)

func FuzzParseSlurperUser(f *testing.F) {
	for _, seed := range []string{
		slurperATCCSV,
		slurperPilotCSV,
		"",
		"   \n",
		"100003,TST_TWR,atc,118.500,40,51.1,0.1,\n",
		"100003,TST_TWR,atc,118.500,40,51.1,0.1,51.2,0.2,51.3,0.3,\n",
		"100003,TST_TWR,atc,118.500,40,NaN,0.1,\n",
		"100003,TST_TWR,atc,118.500,40,91,181,\n",
		"100003,TST_TWR,atc,118.500,40,51.1,0.1,51.2,\n",
		"-1,,atc,118.500,40,51.1,0.1,\n",
		"\"unterminated,100003,TST_TWR,atc\n",
		"100003,\"TST,TWR\",atc,118.500,40,51.1,0.1,\n",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, body string) {
		user, err := ParseSlurperUser([]byte(body))
		if err != nil {
			if user != nil {
				t.Fatalf("error %v returned with a non-nil user", err)
			}

			return
		}

		if user == nil {
			t.Fatal("nil user without an error")
		}

		if user.CID <= 0 {
			t.Fatalf("cid = %d, want > 0", user.CID)
		}

		if len(user.Connections) == 0 {
			t.Fatal("no connections but no error")
		}

		for i, conn := range user.Connections {
			if conn.CID <= 0 {
				t.Fatalf("connection %d cid = %d", i, conn.CID)
			}

			if conn.Callsign == "" {
				t.Fatalf("connection %d has an empty callsign", i)
			}

			if conn.FacilityType == "" {
				t.Fatalf("connection %d has an empty facility type", i)
			}

			if math.IsNaN(conn.Frequency) || math.IsInf(conn.Frequency, 0) || conn.Frequency < 0 {
				t.Fatalf("connection %d frequency = %v", i, conn.Frequency)
			}

			if conn.VisualRange < 0 {
				t.Fatalf("connection %d visual range = %d", i, conn.VisualRange)
			}

			checkPosition(t, i, "position", conn.Position)

			for j, point := range conn.SecondaryPositions {
				checkPosition(t, i, "secondary position", point)

				if point.Latitude == 0 && point.Longitude == 0 {
					t.Fatalf("connection %d secondary position %d is the 0,0 sentinel", i, j)
				}
			}
		}
	})
}

func checkPosition(t *testing.T, conn int, what string, point LatLon) {
	t.Helper()

	if math.IsNaN(point.Latitude) || math.IsInf(point.Latitude, 0) ||
		math.IsNaN(point.Longitude) || math.IsInf(point.Longitude, 0) {
		t.Fatalf("connection %d %s is not finite: %+v", conn, what, point)
	}

	if point.Latitude < -maxLatitude || point.Latitude > maxLatitude {
		t.Fatalf("connection %d %s latitude out of range: %v", conn, what, point.Latitude)
	}

	if point.Longitude < -maxLongitude || point.Longitude > maxLongitude {
		t.Fatalf("connection %d %s longitude out of range: %v", conn, what, point.Longitude)
	}
}

func FuzzFeedDecode(f *testing.F) {
	for _, seed := range []string{
		feedJSON,
		`{}`,
		`{"pilots":null,"controllers":[],"atis":null}`,
		`{"general":{"update_timestamp":"1980-01-01T00:00:00Z"}}`,
		`{"pilots":[{"cid":1,"flight_plan":null,"text_atis":null}]}`,
		`{"pilots":[{"flight_plan":{"flight_rules":"I"}}],"facilities":[{"id":4}]}`,
		`{"general":{"version":3,"connected_clients":-1}}`,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(_ *testing.T, data []byte) {
		var feed Feed

		err := json.Unmarshal(data, &feed)
		if err != nil {
			return
		}
		// Whatever decoded, the lookups must not panic.
		if _, ok := feed.PilotByCallsign("TST100"); ok {
			_ = feed.Pilots[0].FlightPlan
		}

		_ = feed.ControllersByCallsign("TST_TWR")
		_, _ = feed.ATISByCallsign("TST_ATIS")
		_ = feed.PrefilesByCallsign("TST300")
		_, _ = feed.FacilityByID(4)
		_, _ = feed.RatingByID(5)
		_, _ = feed.PilotRatingByID(31)
		_, _ = feed.MilitaryRatingByID(7)
	})
}
