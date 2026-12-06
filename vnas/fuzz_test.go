package vnas

import (
	"encoding/json"
	"testing"
)

func FuzzControllerFeedDecode(f *testing.F) {
	for _, seed := range []string{
		controllersJSON,
		`{}`,
		`{"controllers":null}`,
		`{"controllers":[]}`,
		`{"updatedAt":"1980-01-01T00:00:00Z","controllers":[{"positions":[]}]}`,
		`{"controllers":[{"positions":[{"eramData":null,"starsData":null,"frequency":0}]}]}`,
		`{"controllers":[{"positions":[{"starsData":{"assumedTcps":null}}]}]}`,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(_ *testing.T, data []byte) {
		var feed Feed

		err := json.Unmarshal(data, &feed)
		if err != nil {
			return
		}

		if _, ok := feed.ControllerByCID("1234567"); ok {
			_ = feed.Controllers[0].Positions
		}

		_, _ = feed.ControllerByCallsign("TST_35_CTR")

		_ = feed.ControllersByArtcc("ZAU")
		for i := range feed.Controllers {
			_, _ = feed.Controllers[i].PrimaryPosition()
			_, _ = feed.Controllers[i].PositionByID("missing")
			_ = feed.Controllers[i].Role.Valid()
			_ = feed.Controllers[i].VatsimData.UserRating.Valid()

			_, _ = feed.Controllers[i].VatsimData.ParseCID()
			for j := range feed.Controllers[i].Positions {
				_ = feed.Controllers[i].Positions[j].PositionType.Valid()
				_ = feed.Controllers[i].Positions[j].Frequency.String()
				_ = feed.Controllers[i].Positions[j].Frequency.IsInactive()
			}
		}
	})
}
