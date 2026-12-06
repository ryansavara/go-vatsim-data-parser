// Command datafeed fetches the VATSIM live network data feed and prints a
// short summary.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ryansavara/go-vatsim-data-parser/vatsim"
)

func main() {
	client := vatsim.NewClient(
		vatsim.WithTimeout(20*time.Second),
		vatsim.WithRetry(2, time.Second),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	feed, err := client.GetDataFeed(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("feed version %d generated %s\n",
		feed.General.Version, feed.General.UpdateTimestamp.Format(time.RFC3339))
	fmt.Printf("pilots %d, controllers %d, atis %d, prefiles %d, servers %d\n",
		len(feed.Pilots), len(feed.Controllers), len(feed.ATIS),
		len(feed.Prefiles), len(feed.Servers))

	if len(feed.Pilots) > 0 {
		callsign := feed.Pilots[0].Callsign

		if pilot, ok := feed.PilotByCallsign(callsign); ok {
			fmt.Printf("%s (%d) %.5f,%.5f at %d ft\n",
				pilot.Callsign, pilot.CID, pilot.Latitude, pilot.Longitude, pilot.Altitude)
		}
	}

	if len(feed.Controllers) > 0 {
		callsign := feed.Controllers[0].Callsign

		for _, controller := range feed.ControllersByCallsign(callsign) {
			facility, _ := feed.FacilityByID(controller.Facility)
			rating, _ := feed.RatingByID(controller.Rating)
			fmt.Printf("%s %s %s %s\n",
				controller.Callsign, controller.Frequency, facility.Short, rating.Short)
		}
	}
}
