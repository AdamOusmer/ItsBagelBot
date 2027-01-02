# Projector context

Projector is the Go read-model service: it folds data-owner events into shared Valkey projections and serves cache-oriented reads. It owns projection writes, hydration orchestration, live counter views and leaderboard seeding, while the DB services retain ownership of persistent business records.

See the [shared vocabulary](../../CONTEXT.md) and [context map](../../CONTEXT-MAP.md). Persistent Loyalty counters and Projector's live counter projections are separate views of activity; do not treat a projection as the durable ledger.

## Language

| Term | Meaning here |
| --- | --- |
| Projection | A read-oriented representation of owner data, such as a channel's status, commands, or modules. |
| Fold | Applying a validated owner event to the projection, followed by cache invalidation. |
| Hydration | Loading full user/modules/commands sections from owner RPCs to repair or warm the shared read model. |
| Seed | A foreground-loaded commands/modules section reused by background hydration; a known empty section is still a valid seed. |
| Tier | A read layer: process cache, shared Valkey, or owner RPC fallback. The health endpoint's “data tier” instead names a group of DB services. |
| Invalidation scope | The section to evict, such as status, modules, commands, or live; it is not a reply-template resolver scope. |
| Account incarnation | An account's creation identity used to stop old changes/deletions from reviving or removing a newer account. |
| Counter baseline | A snapshot of lifetime loyalty counters at go-live, used to calculate current-stream overview values. |
| Live counter | Fast bot/channel total projected from counter-bump events and seeded from Loyalty. |
| Board | Shared ranked channel view for processed message/event totals, initialized from Loyalty. |

## Code navigation

| Location | What it does |
| --- | --- |
| [main.go](main.go) | Loads subjects, provisions input streams, registers event folds/RPCs, and aggregates data-tier health. |
| [projector.go](projector.go) | User/module/command change folds, deletion protection, stream lifecycle, go-live warming and counter baseline. |
| [loyalty.go](loyalty.go) | RPC adapter for Loyalty totals and boards. |
| [counters.go](counters.go) | Counter-bump folding, seed timestamps, live totals, board initialization/retry and account cleanup. |
| [hydration/hydrator.go](hydration/hydrator.go) | Background section filling/refreshing with bounded concurrency, per-user gates, and fetch retries. |
| [rpc/dashboard.go](rpc/dashboard.go) | Commands/modules projection reads and replacements; cold reads call owners and seed hydration. |
| [overlays.go](overlays.go) | Powered-by overlay fold: revision-gated link writes, previous-token removal on rotate, tombstone on delete, `overlays` invalidation keyed by token. |
| [rpc/overlays.go](rpc/overlays.go) | `rpc.internal.projector.overlays.powered.resolve`: token to config plus premium flag. Process cache, then Valkey, then the Overlays owner by token with write-back. Premium and alpha read the projected user and ask Users when it is missing ([rpc/users.go](rpc/users.go)). |
| [rpc/status.go](rpc/status.go) | Broadcaster account-status read with cache and Users fallback. A Users not-found reply reads as standard; any other fallback failure replies standard with a `status unavailable` error. |
| [rpc/live.go](rpc/live.go) | Live reads and cold-read escalation to Twitch Outgress's system lane. |
| [rpc/streaminfo.go](rpc/streaminfo.go) | Live flag for the dashboard, without the cold-read escalation of `rpc/live.go`. |
| [shared projection storage/client](../../internal/projection/) | Actual key layout, serialization, revision checks, TTLs, read-client caches, and fetch definitions. |
| [projection contracts](../../internal/domain/rpc/projection/projection.go), [Projector contracts](../../internal/domain/rpc/projector/) | Owner snapshot and Projector-facing RPC shapes. |

## Unified overlays

Projector folds `data.overlays.overlay.changed` by overlay id and revision with
a token hash index ([overlay.go](overlay.go), [rpc/overlay.go](rpc/overlay.go)).
`rpc.internal.projector.overlays.resolve` maps a token hash to
`{user_id, overlay_id, kind, template, revision, generation, allowed, document}`
where `allowed` comes from `overlays.Allowed(kind, premium)`; the document is
withheld when not allowed. Cold reads call `rpc.internal.overlays.powered.by_token` with `token_hash`.
A request with `user_id` and `template` instead finds that channel's system overlay. It skips Valkey:
the process cache keeps it under `owner:<user_id>:<template>`, which every overlay change invalidates.

## TTS overlay

Projector folds `data.overlays.tts.changed` by account and revision, with a
hash index for OBS link redemption. Rotation removes the old hash. Deletion
leaves a tombstone against stale events and owner replies. Missing or expired
entries load through Overlays and fill Valkey. The gateway calls
`rpc.internal.projector.overlays.tts.resolve` and `.check`. Sesame calls
`.settings` before checking its quota with Users.

The cached overlay carries `blocked_viewers`, and `.settings` returns them.

Resolve and check use the projected account's active, banned and voice-plan
state. A missing account projection loads through Users' account snapshot RPC.
Projector broadcasts `controls.tts.revoked.<user_id>` after folding a
rotation, ban revocation or deletion.

## Flow and service boundaries

1. Users, Commands, Modules, and Overlays publish `data.*` changes. One Projector fleet durable group consumes those, Loyalty counter bumps and Twitch stream-status events.
2. `foldEvent` decodes and validates before mutation. Invalid payloads are logged and acknowledged; storage failures return errors for redelivery.
3. Store writes precede invalidation fan-out. Account incarnation/revision protections live in the shared projection store; don't replace them with unconditional hash overwrites.
4. A cold dashboard read calls the owning service over NATS and returns that section; `EnsureAsync` repairs missing settings sections off the foreground path.
5. A go-live event synchronously writes live state and invalidates readers, then triggers full `RefreshAsync`, token warming, and best-effort counter-baseline capture. `SetStreamLive` folds the projected flag under the ingress receipt version: an older event is refused and runs none of those side effects, and the fold reports the prior state used for the go-live edge.
6. Live reads (`rpc/live.go`, `rpc/streaminfo.go`) return the newer of the projected flag and Sesame's versioned `live:<id>` key, so a Helix verdict that restores or clears the key is visible without Projector writing that key. Projector never writes `live:<id>`: a projected flag must not admit watchtime.
7. `HandleCounterBumps` updates bounded live counter views; missing views seed from Loyalty. `SeedBoards` initializes processed-message/event rankings at startup and retries unavailable reads.

## Editing rules and pitfalls

- A projected empty commands/modules list differs from an absent section. Preserve marker/seed semantics so empty configurations do not trigger repeated owner reads.
- `EnsureAsync` fills missing sections; `RefreshAsync` forces refresh. Waiting for hydration gates belongs in background work, not an RPC handler.
- Hydration fetch retries are bounded and stop at once on an owner not-found reply, which logs at debug; store failures do not replay stale snapshots blindly. Protect newer events from older hydration responses.
- Recipe rows are revision gated in the shared store, for single changes and for hydration alike. A deleted recipe leaves an empty row that refuses every later save, since recipe ids are never reused; readers treat an empty row as absent.
- An applied account deletion also clears the channel's recipe run log, reward snapshot and results, follow alert claims, scope notices, game session snapshots, ranked preview frames and the ranked watch marker (`DeleteChannelRecords`). A deletion older than the projected account clears nothing. A new per-channel key family that lives longer than 48 hours needs a clearing path here or in its owner.
- Emit invalidations after successful shared-store mutation. Core NATS broadcasts evict every process cache; a queue subscription would notify only one replica.
- Stream lifecycle writes must remain synchronous before acknowledging the source event. Go-live side effects are best effort and must not turn into lifecycle redelivery requirements.
- This service aggregates Users, Commands, Modules, Loyalty, Notifications and Overlays health. Transactions has its separate billing endpoint.
- Live counter seeding stamps after owner reads so an already-included batch is not counted again. Keep dedup, source-storage-time and seed-barrier behavior in the shared projection implementation.
- This service has no moderation role and no moderation journal RPC.

## Focused validation

Run from the repository root:

```sh
go test ./app/projector/... ./internal/projection/...
go test ./app/projector/hydration ./app/projector/rpc
go test ./app/projector -run 'Counter|Stream|Watchtime'
```

For new projected fields, follow the whole path: owning schema/repository → event/owner snapshot contract → shared store → Projector fold → consuming client.

## Readiness isolation

Data-owner health checks are optional diagnostics with concurrent 500 ms deadlines. An unavailable owner reports degraded status while `/readyz` remains available; warm projections and other owners' events keep working. Cold reads that need the unavailable owner retain their existing errors. Projector's own NATS connection, RPC subscription and stream-consumer checks remain required.
