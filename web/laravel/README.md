# Dashboard (Laravel for Go)

The ItsBagelBot streamer dashboard on Laravel for Go (`go.laravel.com` v0.2.0), serving Inertia pages written in Svelte 5. It replaces the SvelteKit app in `web/dashboard` with the same routes, cookies and pages.

The app has no database. It reads and writes through the owning Go services over NATS and keeps sessions and cache in Valkey.

## Run

```
cp .env.example .env
go run .
```

Needs a reachable NATS server and Valkey. Build the frontend with `bun install` in `web`, then `bun run build` here.

## Dev runtime

```
cp .env.example .env
go run . key:generate
go run -tags dev . serve
```

The `dev` build tag swaps in a fixture runtime: every request is signed in as the fixture account, an in-process NATS answers the dashboard's requests with fixture data, and sessions and cache stay in memory. It needs no NATS server and no Valkey. When `VALKEY_ADDR` (default `127.0.0.1:6379`) answers, the runtime also reads and seeds that Valkey with the fixture activity feed, chat volume, stream counters, queues and public boards at startup. Without it, those Valkey-backed pages stay empty. The default build contains none of it.

## Test

```
VALKEY_TEST_ADDR=127.0.0.1:6379 go test ./...
```

NATS is embedded in the tests. Without `VALKEY_TEST_ADDR` the rig tests skip.

See `AGENTS.md` for layout and rules, and the repository `LICENSE.md` for terms.
