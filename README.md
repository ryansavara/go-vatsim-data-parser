# go-vatsim-data-parser

A Go client for three VATSIM data sources:

| Source | Package | Endpoint |
| --- | --- | --- |
| Live network data feed | `vatsim` | `https://data.vatsim.net/v3/vatsim-data.json` |
| Slurper user connections | `vatsim` | `https://slurper.vatsim.net/users/info` |
| vNAS controller feed (US ARTCCs) | `vnas` | `https://live.env.vnas.vatsim.net/data-feed/controllers.json` |

It has no third-party dependencies, decodes every field documented by the
upstream APIs, validates incoming values, and accepts a caller-supplied
`*http.Client`. Optional polling helpers watch a feed on a schedule and use
conditional requests, so an unchanged feed costs no body transfer.

Note that the two controller sources are not equivalent. The VATSIM data feed
lists controllers worldwide. vNAS is a controller client layer on top of VATSIM
used by US ARTCCs, so its feed covers only controllers connected through vNAS.
Use the `vatsim` package for global coverage and the `vnas` package when you need
vNAS-specific data such as positions, ERAM/STARS sector data, and typed ratings.

Requires Go 1.27 or later, the version `go.mod` declares.

## Installation

```sh
go get github.com/ryansavara/go-vatsim-data-parser
```

## Usage

### Network data feed

The feed describes every pilot, controller and ATIS position connected to the
network and is regenerated every 15 seconds.

```go
client := vatsim.NewClient()

feed, err := client.GetDataFeed(ctx)
if err != nil {
    return err
}

fmt.Println(feed.General.UpdateTimestamp, feed.General.ConnectedClients)

if pilot, ok := feed.PilotByCallsign("TST100"); ok && pilot.FlightPlan != nil {
    fmt.Println(pilot.FlightPlan.Departure, "->", pilot.FlightPlan.Arrival)
}

for _, controller := range feed.ControllersByCallsign("TST_TWR") {
    facility, _ := feed.FacilityByID(controller.Facility)
    rating, _ := feed.RatingByID(controller.Rating)
    fmt.Println(controller.Callsign, facility.Short, rating.Short)
}
```

Every collection is a plain slice, so iterating all connected pilots is direct:

```go
for _, pilot := range feed.Pilots {
    fmt.Printf("%-8s %9.4f %9.4f %6d ft %3d kt\n",
        pilot.Callsign, pilot.Latitude, pilot.Longitude, pilot.Altitude, pilot.Groundspeed)
}
```

`Feed` exposes each collection the API sends, along with lookup helpers:

| Field | Contents |
| --- | --- |
| `General` | Feed version, generation time, connected client counts |
| `Pilots` | Connected pilots, including filed flight plans |
| `Controllers` | Connected controller positions |
| `ATIS` | ATIS positions, including decoded text |
| `Servers` | Network server list |
| `Prefiles` | Filed flight plans without a connection |
| `Facilities` | Controller facility lookup table |
| `Ratings` | Controller rating lookup table |
| `PilotRatings` | Pilot rating lookup table |
| `MilitaryRatings` | Military rating lookup table |

Helpers: `PilotByCallsign`, `ControllersByCallsign`, `ATISByCallsign`,
`PrefilesByCallsign`, `FacilityByID`, `RatingByID`, `PilotRatingByID`,
`MilitaryRatingByID`. Callsign matching is case-insensitive.

Field semantics:

- `Pilot.FlightPlan` is `nil` when no flight plan is filed.
- `Controller.TextATIS` and `ATIS.TextATIS` are `nil` when not set.
- Facility, controller rating, pilot rating and military rating values are
  integer IDs. The feed ships the lookup tables with every response; use the
  `*ByID` helpers for display names rather than hardcoding IDs. Do not bit-test
  pilot or military ratings: their IDs are bit-field-shaped (`0,1,3,7,15,31,63`)
  but only the table values are valid, and VATSIM has renumbered them before.
- `General.Reload`, `General.Update` and `Server.ClientsConnectionAllowed` are
  deprecated upstream. They are decoded and marked deprecated in Go, so
  `staticcheck` reports their use.

### Slurper user connections

The slurper reports the individual connections of a single user as CSV, one row
per connection:

```
cid, callsign, facility type, frequency, visual range, lat, lon, <lat,lon>...
```

Pilot rows leave frequency and visual range empty. Controllers may hold a primary
position plus secondary position points and ATIS connections, so a single user
usually produces several rows.

```go
user, err := client.GetSlurperUser(ctx, 1234567)
if errors.Is(err, vatsim.ErrUserNotFound) {
    return nil // the user is not connected
}
if err != nil {
    return err
}

for _, conn := range user.Connections {
    fmt.Println(conn.Callsign, conn.FacilityType, conn.Frequency, conn.Position)

    for _, point := range conn.SecondaryPositions {
        fmt.Println("  secondary", point.Latitude, point.Longitude)
    }
}
```

The parser handles trailing commas, blank lines, secondary points reported as
`0,0` when unset (discarded), and more than the four documented pairs. An empty
response body indicates an offline user and returns `ErrUserNotFound`.
`ParseSlurperUser` parses cached CSV without a client.

Convenience helpers: `SlurperConnection.IsATIS`, `SlurperConnection.IsPilot`,
`SlurperUser.Primary`, `SlurperUser.ATC` and `SlurperUser.ByFacility`.

### vNAS controller feed (United States)

vNAS is a controller client layer on top of VATSIM, used by US ARTCCs, so this
feed lists only controllers connected through vNAS. For worldwide controllers use
`vatsim.Feed.Controllers`; use this package for vNAS position, sector and rating
detail.

The client reads the live environment by default. `vnas.Sweatbox1FeedURL`,
`vnas.Sweatbox2FeedURL` and `vnas.TestFeedURL` can be selected with
`vnas.WithFeedURL`.

```go
client := vnas.NewClient()

feed, err := client.GetControllerFeed(ctx)
if err != nil {
    return err
}

for _, controller := range feed.ControllersByArtcc("ZAU") {
    position, ok := controller.PrimaryPosition()
    if !ok {
        continue
    }

    fmt.Println(controller.VatsimData.Callsign, position.Frequency, position.PositionType)
}
```

Feed semantics:

- `Position.Frequency` and `VatsimData.PrimaryFrequency` are integer hertz.
  `vnas.Frequency` renders megahertz, and `IsInactive` reports the `199998000`
  value used for controllers without an active frequency.
- `Position.EramData`, `Position.StarsData` and `Position.PositionShortName` are
  nullable and decode to pointers.
- `VatsimData.CID` arrives as a string; `ParseCID` converts it.
- `Role`, `PositionType`, `UserRating` and `VatsimFacilityType` are string enums
  with constants and a `Valid` method, so upstream changes are detectable.

Helpers: `ControllerByCID`, `ControllerByCallsign`, `ControllersByArtcc`,
`PositionByID` and `PrimaryPosition`.

## Polling and watching

`WatchDataFeed` (VATSIM data feed) and `WatchControllerFeed` (vNAS feed) poll on
a schedule and return a channel of updates that closes when the context ends:

```go
updates, err := client.WatchDataFeed(ctx, vatsim.MinWatchInterval)
if err != nil {
    return err
}

for update := range updates {
    if update.Err != nil {
        log.Println("poll failed:", update.Err)

        continue
    }

    fmt.Println(update.Value.General.UpdateTimestamp, len(update.Value.Pilots))
}
```

Behaviour:

- The first fetch happens immediately, then one fetch per interval. Fetches never overlap.
- The minimum interval is `MinWatchInterval`, 15 seconds for both feeds, enforced with `ErrInvalidConfig`.
- Responses answered with `304 Not Modified` are not delivered, and neither are snapshots whose
  update timestamp repeats, so a delivery always carries new data.
- The channel holds a single snapshot and is meant for a single consumer. A consumer slower than the
  interval misses intermediate snapshots, counted in `FeedUpdate.Coalesced`.
- Fetch errors are delivered on the same channel and polling continues.
- The channel is closed when the context is done.

Requests are conditional: the first response records `ETag` and `Last-Modified`, and later requests
send them back. An unchanged feed is answered with `304` and an empty body, so polling transfers no
payload. Watchers keep that cache internally; a manual loop can use `GetDataFeedIfChanged` or
`GetControllerFeedIfChanged` with a `FeedCache`.

## Configuration

`vatsim.NewClient` and `vnas.NewClient` accept the same options:

| Option | Default | Description |
| --- | --- | --- |
| `WithHTTPClient(*http.Client)` | internal client | Use a custom transport, proxy, or cookie jar |
| `WithTimeout(time.Duration)` | 30s | Per-attempt deadline, applied through the request context |
| `WithRetry(count, delay)` | no retries | Additional attempts, with a fixed delay between them |
| `WithDataFeedURL(url)` | VATSIM feed URL | Override the data feed endpoint (`vatsim` only) |
| `WithSlurperURL(url)` | `https://slurper.vatsim.net` | Override the slurper base URL (`vatsim` only) |
| `WithFeedURL(url)` | live vNAS URL | Override the vNAS feed endpoint (`vnas` only) |

Retries cover transport errors and the `408`, `429`, `500`, `502`, `503` and
`504` status codes. Other 4xx responses fail immediately, as do permanent
transport failures such as certificate and unknown-host errors. A `Retry-After`
header is honoured when it asks for a longer wait than the configured delay.
Context cancellation stops the retry loop.

## Error handling

```go
feed, err := client.GetDataFeed(ctx)

var httpErr *vatsim.HTTPError
switch {
case errors.Is(err, context.DeadlineExceeded):
    // the caller's deadline or WithTimeout expired
case vatsim.IsStatus(err, http.StatusTooManyRequests):
    // rate limited
case errors.As(err, &httpErr):
    log.Println(httpErr.StatusCode, httpErr.Status, string(httpErr.Body))
}
```

Exported sentinels:

| Sentinel | Meaning |
| --- | --- |
| `vatsim.ErrStatus` / `vnas.ErrStatus` | Wrapped by every non-2xx response error |
| `vatsim.ErrUserNotFound` | The slurper returned an empty body |
| `vatsim.ErrMalformedConnection` | A slurper row does not match the documented layout |
| `vatsim.ErrInvalidValue` | A field parsed but carries an impossible value |
| `vatsim.ErrInvalidConfig` / `vnas.ErrInvalidConfig` | Unusable configuration, such as a watch interval below the minimum |

Response bodies attached to `vatsim.HTTPError` are capped at 2 KB, both in the
error value and in what is read from the connection, so a large error page cannot
be retained in memory.

## Validation

The slurper parser rejects values that would otherwise corrupt downstream
consumers: non-finite numbers (`NaN`, `Inf`), latitudes outside ±90, longitudes
outside ±180, non-positive CIDs, empty callsigns, and negative frequencies or
visual ranges. Malformed rows return `ErrInvalidValue` or
`ErrMalformedConnection` with the row number.

## Development

```sh
go test ./...                                     # hermetic test suite
go test -race -shuffle=on ./...
golangci-lint run ./...                           # configuration in .golangci.yml

go test -run=^$ -bench . -benchmem ./vatsim ./vnas

go test -run=^$ -fuzz=FuzzParseSlurperUser -fuzztime=30s ./vatsim
go test -run=^$ -fuzz=FuzzFeedDecode -fuzztime=30s ./vatsim
go test -run=^$ -fuzz=FuzzControllerFeedDecode -fuzztime=30s ./vnas

VATSIM_LIVE_TEST=1 go test -run TestLive ./...    # requires network access
```

Test fixtures are synthetic and embedded in the test files; no data files are
required. Fuzz targets cover the slurper CSV parser and both JSON feeds, asserting
that hostile input produces errors rather than panics or out-of-range values.

Live tests are skipped by default. They verify the real APIs: every enum value
must match the documentation, every referenced facility and rating must resolve,
and a strict `DisallowUnknownFields` decode fails when an upstream payload gains
a field the library does not model. That failure is the signal that the structs
need updating, and it runs on a weekly CI schedule.

## Examples

Runnable examples live in `examples/`:

```sh
go run ./examples/datafeed
go run ./examples/slurper 1234567
go run ./examples/vnas
go run ./examples/watch
```

## References

- [VATSIM network data feed](https://vatsim.dev/api/data-api/get-network-data)
- [VATSIM slurper user info](https://vatsim.dev/api/slurper-api/get-user-info)
- [vNAS controller feed for US ARTCCs](https://docs.virtualnas.net/data-admin/controller-feed/)

## License

MIT, see [LICENSE](LICENSE).
