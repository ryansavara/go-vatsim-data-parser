// Command slurper prints the current connections of one or more VATSIM users.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/ryansavara/go-vatsim-data-parser/vatsim"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("usage: %s <cid>...", os.Args[0])
	}

	client := vatsim.NewClient(vatsim.WithTimeout(10 * time.Second))
	ctx := context.Background()

	for _, raw := range os.Args[1:] {
		cid, err := strconv.Atoi(raw)
		if err != nil {
			log.Fatalf("invalid cid %q: %v", raw, err)
		}

		user, err := client.GetSlurperUser(ctx, cid)
		if errors.Is(err, vatsim.ErrUserNotFound) {
			fmt.Printf("%d: not connected\n", cid)
			continue
		}

		if err != nil {
			log.Fatal(err)
		}

		for _, conn := range user.Connections {
			fmt.Printf("%d %s %s", conn.CID, conn.Callsign, conn.FacilityType)

			if conn.FacilityType.IsATC() {
				fmt.Printf(" %.3f MHz range %d NM", conn.Frequency, conn.VisualRange)
			}

			fmt.Printf(" position %.5f,%.5f", conn.Position.Latitude, conn.Position.Longitude)

			for _, secondary := range conn.SecondaryPositions {
				fmt.Printf(" +secondary %.5f,%.5f", secondary.Latitude, secondary.Longitude)
			}

			if conn.IsATIS() {
				fmt.Print(" (ATIS)")
			}

			fmt.Println()
		}
	}
}
