# AGENTS.md

Library only, no binary. Zero third-party dependencies is a hard rule: `go.sum`
stays empty, and no new module without approval.

## Upstream facts

- VATSIM feed: `https://data.vatsim.net/v3/vatsim-data.json`. The docs' bare
  `/vatsim-data.json` 404s. Regenerated every 15s; `max-age=15`, `last-modified`,
  no `ETag`.
- vNAS feed: sends `ETag` and `last-modified`; updates in real time.
- vNAS covers US ARTCCs only, a subset of the worldwide controllers in the VATSIM
  feed. Never present the two as equivalent.
- Conditional GET returns `304` on both. Never add cache-busting `?t=` params:
  Cloudflare ignores them and still sends the full body.
- Slurper: `slurper.vatsim.net/users/info?cid=`, CSV, one row per connection
  (position, secondaries, ATIS). An empty body means the user is offline.
- Quirks already handled, do not "fix": trailing commas, unset secondary points
  as `0,0`, more than four secondary pairs, empty pilot frequency/range.
- Type quirks: VATSIM frequency is a MHz string and `transponder` a string; vNAS
  frequency is a Hz integer and `cid` a string; `qnh_mb` is an integer; pilot
  `flight_plan` is nullable, prefile always has one.
- `general.reload`, `general.update` and `servers.clients_connection_allowed` are
  deprecated upstream but still sent.

## Decisions not to revisit

- Ratings are IDs resolved through the feed's lookup tables, never bitmasks.
  The pilot IDs are bit-field-shaped (`0,1,3,7,15,31,63`) but the mask semantics
  were never documented and VATSIM renumbered the levels in 2020 (old `P1-P5`
  became `P0-P4`). A `Has(bit)` helper was tried and reverted; the `*ByID`
  lookups must stay exact matches, so values like `2`, `5` or `16` stay unknown.
- No facility/rating ID constants; names come from the lookup tables in each
  response.
- Retries use a fixed delay that a `Retry-After` header can lengthen, and cover
  only transport errors plus `408`, `429`, `500`, `502`, `503`, `504`.
- Timeout is applied per attempt through the request context, not
  `http.Client.Timeout`, so a caller-supplied client still gets it.
- Watchers: 15s minimum for both feeds, immediate first fetch, no overlap, skip
  `304` and repeated update timestamps, latest-wins with `Coalesced`, errors on
  the same channel, close when the context ends.
- `FeedCache` is deliberately not concurrency-safe; one per watcher.
- `FeedUpdate` and `HTTPError` alias internal types on purpose; verified usable
  from an external module.
- Error bodies are truncated to 2 KB.
- Slurper validation (finite numbers, ±90/±180, CID>0, non-empty callsign,
  non-negative frequency/range) is intentional.

## Tests

- Fixtures are synthetic and embedded in `_test.go`: CIDs `1234567` or below
  `800000`, generic names and callsigns, 1980 timestamps. Never commit real
  VATSIM data.
- Live tests need `VATSIM_LIVE_TEST=1`. The `DisallowUnknownFields` schema tests
  are the drift alarm: model new fields, do not loosen decoding.
- Fuzz targets: `FuzzParseSlurperUser`, `FuzzFeedDecode`,
  `FuzzControllerFeedDecode`. Crashers land in `testdata/fuzz/`.

## Gates

- `make check` (gofmt, vet, golangci-lint, `go test -race -shuffle=on`) must pass.
- `go.mod` declares `go 1.27.0`; the local toolchain is 1.27.4 and
  `GOTOOLCHAIN=local` prevents downloads, so keep the directive at a version an
  installed toolchain satisfies.
- Lint is strict and applies to test files (`noinlineerr`, `varnamelen`,
  `wsl_v5`); zero issues required.

## Workflows, release, renovate

- Actions are SHA-pinned with version comments; workflow-level `permissions: {}`
  with minimal job permissions, `timeout-minutes` on every job, and no `${{ }}`
  inside `run:` blocks (use `env:`).
- `persist-credentials: false` on checkout everywhere except `tag.yml`, which
  pushes a tag with `git` and therefore needs the credentials. That exception is
  deliberate; do not "harden" it away.
- A pushed `v#.#.#` tag is the only release trigger: `tag.yml` creates and pushes
  it and `release.yml` reacts to it. Never dispatch `release.yml` from `tag.yml`
  as well, or every release runs twice.
- Release needs a `v#.#.#` tag, verifies the `go.mod` module path, publishes
  source only, then warms the proxy and pkg.go.dev.
- Renovate: 14-day soak; automerge non-major Go/actions (Go grouped) and
  allowlisted action majors; `lockFileMaintenance` is disabled on purpose
  because dependency PRs already refresh `go.sum`.
- The live-contract CI job runs only on schedule or manual dispatch.

## Docs

The README is user-facing: update it with API, watch, error or scope changes.

- https://vatsim.dev/api/data-api/get-network-data
- https://vatsim.dev/api/slurper-api/get-user-info
- https://docs.virtualnas.net/data-admin/controller-feed/
