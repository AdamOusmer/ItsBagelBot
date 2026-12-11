# Dashboard (Laravel for Go)

The streamer dashboard, ported from the SvelteKit app in `web/dashboard` to Laravel for Go (`go.laravel.com` v0.2.0) with Inertia and Svelte 5. Pages moved verbatim from the original; `web/dashboard` defines the behavior.

The repository root `AGENTS.md` is binding and wins over anything here.

## Data

- No Laravel database layer: no database drivers, migrations, seeders, models, factories, or database-backed queue, cache or session.
- Data comes from the owning Go services over NATS request-reply (`pkg/bus`, via `platform/rpc` and `services`). Sessions and cache live in Valkey (`pkg/valkey`, via `platform/store`).
- No raw NATS or Valkey clients or Lua in handlers. Extend the shared package instead.

## Layout

- `bootstrap/` application options, middleware stack, session and cache stores.
- `routes/` route tables. `handlers/` one package per resource. `middleware/` app middleware.
- `services/` backend access, built in `services.New`, read with `services.From(ctx)`.
- `platform/` session, forms, RPC, cache fabric and other shared pieces. `kit/` shared helpers. `web/laravel-admin` imports both, so their exported symbols stay additive.
- `resources/js/pages/` Inertia pages; `resources/js/routes.ts` maps each component to its route id and layout. `web/kit/inertia` provides the `$app/*` shim.
- `tests/` the test rig (`tests.New`, `tests.NewRig`); `tests/feature/` feature tests.

## Docs

Framework docs for the installed version: `$(go list -m -f '{{.Dir}}' go.laravel.com)/docs/*.md`. Read them before using a framework feature; do not guess from Laravel PHP. Skills under `.agents/skills/` are optional, and the database and models skill does not apply here.

## Commands

- Tests: `go test ./...` from `web/laravel`. Rig and feature tests need Valkey: start a local `valkey-server` and set `VALKEY_TEST_ADDR`, otherwise they skip. NATS is embedded.
- Compile check: `go build -o /dev/null .` and `go vet ./...`. Format: `gofmt -w`.
- Frontend (Node and npm, not bun): `npm ci`, then `npm run check` and `npm run build` here.
