// Command vnas prints the controllers currently connected through vNAS.
//
// vNAS is a controller client layer on top of the VATSIM network used by US
// ARTCCs, so this feed covers only controllers connected through vNAS. For
// worldwide controller coverage use the vatsim package and vatsim.Feed.Controllers.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ryansavara/go-vatsim-data-parser/vnas"
)

func main() {
	client := vnas.NewClient(vnas.WithTimeout(10 * time.Second))
	ctx := context.Background()

	feed, err := client.GetControllerFeed(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("vNAS (US ARTCCs): %d controllers, updated %s\n",
		len(feed.Controllers), feed.UpdatedAt.Format(time.RFC3339))

	if len(feed.Controllers) == 0 {
		fmt.Println("no controllers connected through vNAS right now")

		return
	}

	artcc := feed.Controllers[0].ArtccID

	for i, controller := range feed.ControllersByArtcc(artcc) {
		if i == 5 {
			fmt.Printf("... and %d more in %s\n", len(feed.Controllers)-i, artcc)

			break
		}
		cid, _ := controller.VatsimData.ParseCID()
		fmt.Printf("%d %-12s role=%-10s rating=%-12s facility=%s\n",
			cid, controller.VatsimData.Callsign, controller.Role,
			controller.VatsimData.RequestedRating, controller.PrimaryFacilityID)

		for _, position := range controller.Positions {
			fmt.Printf("  %-10s %-28s %-6s %s active=%t primary=%t\n",
				position.FacilityID, position.PositionName, position.PositionType,
				position.Frequency, position.IsActive, position.IsPrimary)
		}
	}
}
