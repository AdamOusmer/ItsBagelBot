# Admin (Laravel for Go)

The staff admin console, ported from the SvelteKit app in `web/admin` to Laravel for Go (`go.laravel.com` v0.2.0) with Inertia and Svelte 5. Pages moved verbatim; `web/admin` defines the behavior.

The repository root `AGENTS.md` is binding and wins over anything here. `web/laravel/AGENTS.md` applies where it does not conflict.

## Data

- No Laravel database layer: no database drivers, migrations, seeders, models, factories, or database-backed queue, cache or session.
- Data comes from the owning Go services over NATS (`pkg/bus`, via `web/laravel/platform/rpc` and `services`). Sessions and cache live in Valkey under the `laravel:admin:` prefix.
- No raw NATS or Valkey clients or Lua in handlers. Extend the shared package instead.
- Staff access is checked per request through `access` (`access.RequireRole`). Public routes are listed in `middleware/staff.go`.

## Layout

- `bootstrap/` options, middleware, stores, ticks. `routes/` route tables. `access/` staff roles and permission keys.
- `handlers/` one package per area. `actions/` shared mutations. `services/` backend access via `services.From(ctx)`.
- Imports `web/laravel/{platform,kit}`: their exported symbols are additive-only.
- `tests/` the admin rig (`tests.New`, `tests.NewRig`, `Rig.AnswerAdmin`); `tests/feature/` feature tests.

## Docs

Framework docs for the installed version: `$(go list -m -f '{{.Dir}}' go.laravel.com)/docs/*.md`.

## Commands

- Tests: `go test ./...` from `web/laravel-admin`. Rig tests need a local `valkey-server` and `VALKEY_TEST_ADDR`, otherwise they skip. NATS is embedded.
- Compile check: `go build -o /dev/null .` and `go vet ./...`. Format: `gofmt -w`.
- Frontend (Node and npm, not bun): `npm ci`, then `npm run check` and `npm run build` here.
