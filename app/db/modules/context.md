# Modules data service

Agent guide for `app/db/modules`. For unfamiliar terms see [shared vocabulary](../../../CONTEXT.md). For ownership see [app map](../../../CONTEXT-MAP.md).

## Responsibility and boundaries

Owns broadcaster module enablement/config JSON, channel quote books, channel
giveaway winners, lifetime personality feed tallies, recipe variables, named
countdowns, recipe cooldown windows over one day,
and sealed Govee/Spotify credentials in the MySQL schema selected by `DB_SCHEMA`.
Sesame implements module behavior, Gossip contacts external integrations, and
Projector maintains the shared configuration projection.
Loyalty module configuration lives here, but balances/counters live in Loyalty.

## Nomenclature

| Term / identifier | Meaning here |
| --- | --- |
| `user_id` | Owning broadcaster's numeric Twitch ID. |
| Module / `ModuleView` | Named feature's enabled flag, configuration blob and revision. |
| `configs` | Module-specific JSON; shared validators and runtime module define its shape. |
| `SetNow` | Synchronous replacement returning committed views. |
| `Patch` / `PatchExisting` | Partial-key merge / update guarded by both existing row ID and revision. |
| Revision / `__rev` | Concurrency version represented in durable row/config handling. |
| `__account_created_at` | Internal loyalty-config stamp for the Users account incarnation. |
| Quote number | Channel-local public quote identifier, distinct from Ent row ID. |
| Feed counter | Lifetime bagel feed total summed across a legacy base and feed slots. |
| Feed receipt | Required permanent event identity, channel tally and stored committed total readout for retry-safe feeding. |
| Channel feed counter | Broadcaster-local lifetime feed total used for ranking. |
| Credential custody | Separate sealed storage; secrets never enter projected config blobs. |
| Spotify app / grant | Broadcaster-owned client credentials / granted refresh token and scopes. |

## Where to start

| File | Role |
| --- | --- |
| [main.go](main.go) | Boot, event consumers, Users account-instance resolver and RPC registration. |
| [repository/modules.go](repository/modules.go) | Cached lists, synchronous SetNow/Patch/PatchExisting, publication and reprojection. |
| [repository/loyalty_instance.go](repository/loyalty_instance.go) | Loyalty instance stamps and canonical-account-guarded snapshot cleanup. |
| [repository/quotes.go](repository/quotes.go) | Quote numbering, CRUD, random reads, date correction and race retries. |
| [repository/giveaway_winners.go](repository/giveaway_winners.go) | Winner records, delivery updates, paged history and recent winner checks. |
| [repository/personality.go](repository/personality.go) | Atomic feed increments, receipts and leaderboard reads. |
| [repository/personality_slots.go](repository/personality_slots.go) | Global feed slots, total reads and additive slot initialization. |
| [repository/govee.go](repository/govee.go), [spotify.go](repository/spotify.go) | AEAD key/token/app custody and safe status metadata. |
| [repository/variables.go](repository/variables.go) | Recipe variables with the per-channel name budget. |
| [repository/cooldowns.go](repository/cooldowns.go) | Long window claims, releases and extensions under Ent row locks. Cleanup selects bounded ID batches and checks expiry again on delete. |
| [repository/countdown.go](repository/countdown.go) | Named countdowns, leased completion delivery and 31-day operation replay ledger. New deliveries are claimed before retries, and an undelivered one is dropped after the same 31 days. |
| [repository/cooldown_mover.go](repository/cooldown_mover.go) | Leased hourly job moving rows with 25 hours or less left into Valkey markers. |
| [repository/schema.go](repository/schema.go) | `MigrateSchema`: MySQL clusters cooldown claims and giveaway winners on their natural keys. |
| [rpc/recipe_state.go](rpc/recipe_state.go) | `variable.*` and `cooldown.*` verbs. |
| [rpc/countdown.go](rpc/countdown.go) | `countdown.start`, `add`, `peek`, and leased completion `claim`/`progress`/`ack` verbs. |
| [rpc/dashboard.go](rpc/dashboard.go) | Module list/upsert/patch and integration-custody wiring. |
| [rpc/quotes.go](rpc/quotes.go), [personality.go](rpc/personality.go) | Quote and feed RPC surfaces. |
| [rpc/giveaway.go](rpc/giveaway.go) | Winner record, delivery, history and eligibility lookup RPCs. |
| [rpc/govee.go](rpc/govee.go), [spotify.go](rpc/spotify.go) | Dashboard credential setup plus internal unseal verbs. |
| [ent/schema/](ent/schema/) | Durable entity schemas. Other Ent files are generated. |

Contracts: [modules RPC](../../../internal/domain/rpc/modules/),
[projection RPC](../../../internal/domain/rpc/projection/),
[data events](../../../internal/domain/event/data/data_events.go),
[validation](../../../internal/domain/validate/), and
[module reply-template fields](../../../internal/domain/modulevars/templates.go).

## Flow and contracts

- Default dashboard prefix `rpc.modules`: `list`, `upsert`, `patch`,
  `patch-existing`, with quote verbs under `.quote`, winner history under
  `.giveaway`, feed verbs under `.personality`, and recipe state under
  `.variable`, `.cooldown`, and `.countdown`.
- A long cooldown is refused from a Valkey marker first (key and TTL rules in
  `internal/domain/automation/cooldown_marker.go`); a moved window exists only as its marker.
- Dashboard upsert uses `SetNow`, persists immediately and returns committed views.
  Events publish persisted revisions; lists have a local five-minute cache.
- Patch reads current state, merges supplied keys and advances revision. Stale
  `ExpectedRev` produces `Conflict`; absent expected revision allows last-write-wins.
  `patch-existing` requires both ExpectedID and ExpectedRev, conflicts for missing
  or replaced rows, and never creates a new module.
- Module-change broadcasts invalidate every local cache; grouped reprojection
  requests republish persisted rows, and grouped account deletion sweeps owned data.
- `rpc.internal.projection.modules.get` serves secret-free repair views.
  Loyalty config resolves Users' current account creation timestamp before writes.
- The Alerts row stores both Chat Alerts and Premium voice settings in flat
  string-valued JSON. The Chat Alerts and Voice pages both edit `cheerTts` and
  `subTts`. Sesame applies defaults for missing keys on existing rows. Users owns
  the master voice switch and allowance.
- Govee/Spotify use optional `TINK_KEYSET_PATH` custody, with distinct internal
  decrypt surfaces for Gossip. Read the RPC files for subject environment overrides.

## Invariants and pitfalls

- Keep interactive SetNow and Patch synchronous: replies carry committed revisions
  required by projection gates. Review revision/instance tests when changing writes.
  Generic ConfigsJSON validates JSON; module runtime code defines feature-specific fields.
- Loyalty configs retain their instance stamp. Missing canonical Users identity
  must be an explicit matching not-found reply, not an outage/refusal interpreted
  as absence. Deletion captures module/credential/quote rows, checks account
  incarnation, then transactionally deletes only unchanged captured rows.
  Newer stamped loyalty state prevents stale cleanup of a replacement account.
  Deletion also removes the channel's feed tally, so it leaves the feed board
  and the ranked count, while the global feed total stays.
- Module configs are cleartext projections. Store Govee keys, Spotify refresh
  tokens and client secrets only through the custody repositories; AEAD labels
  distinguish secret types and owning broadcasters.
- Each broadcaster supplies their own Spotify app. Unknown stored scopes mean
  stale consent, not fully granted permissions. Rotation checks the previous token;
  a refresh failure marks matching stored consent for reconnect instead of silently
  clearing it. Rotation can preserve existing scopes.
- Quote numbers use max+1 and retain holes after deletion; do not renumber an
  existing quote book. Maximum text length is 450; conflicting adds retry boundedly.
  The number of a deleted last quote is given out again, so a removal that also
  carries the quote text deletes only the quote with that number and text. A dashboard
  edit carries the text and date it was opened with and is refused when they changed.
- Giveaway records are keyed by channel, round and slot. Modules stores only
  winners and their claim state and delivery time. Account deletion captures the
  channel's highest visible winner ID and deletes through that ID after checking
  the account incarnation. MySQL allocates auto-increment IDs before commit, so
  a concurrent insert with a lower ID can commit after capture and still be
  deleted. This race is accepted. Higher IDs survive the sweep.
- Global feed total and channel tallies are distinct durable values. The daily
  total and hot sorted-set view live in Sesame's Valkey, not these tables.
  Row 1 remains the legacy base, including increments from older pods. Slot
  initialization inserts missing rows 2 through 257 at zero without rewriting
  existing data or locking existing rows for update. New feeds hash their event
  identity to a slot; total reads sum the base and all slots. Redistribution at
  the integer limit changes only slots and preserves the legacy base.
- A nonempty feed event identity is required. Its receipt and global/channel
  increments commit together. The reply total is a committed lower bound read
  after commit, not the feeding's ordinal; concurrent feeds can return the same
  total. That readout is stored in the receipt and replay returns the stored
  value. A failed post-commit read or receipt update returns an error; retrying
  the same identity finishes the readout without incrementing again.
- Keep `ent/runtime` imported. `DeleteAccount` uses guarded snapshot cleanup; the
  older `DeleteAllForUser` helper has different best-effort custody semantics.

## Focused checks

From repository root:

```sh
go test ./app/db/modules ./app/db/modules/repository ./app/db/modules/rpc
go run -mod=mod entgo.io/ent/cmd/ent generate --feature sql/upsert,sql/lock ./app/db/modules/ent/schema
```

Use `modules_test.go` and `patch_existing_test.go` for interactive saves/conflicts,
`loyalty_instance_test.go` for lifecycle guards, and credential/feed/quote tests
for the relevant sub-store.
CI regeneration/race checks: [main.yml](../../../.github/workflows/main.yml).
