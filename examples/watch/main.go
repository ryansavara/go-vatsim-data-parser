// Command watch polls the live data feed and prints one line per update. It
// exits after the third update.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/ryansavara/go-vatsim-data-parser/vatsim"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client := vatsim.NewClient()

	updates, err := client.WatchDataFeed(ctx, vatsim.MinWatchInterval)
	if err != nil {
		log.Fatal(err)
	}

	var seen int

	for update := range updates {
		if update.Err != nil {
			log.Println("poll failed:", update.Err)

			continue
		}

		fmt.Printf("%s  pilots=%d controllers=%d atis=%d coalesced=%d\n",
			update.Value.General.UpdateTimestamp.Format("15:04:05"),
			len(update.Value.Pilots),
			len(update.Value.Controllers),
			len(update.Value.ATIS),
			update.Coalesced)

		seen++
		if seen == 3 {
			return
		}
	}
}
