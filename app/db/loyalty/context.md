# Loyalty data service

Agent guide for `app/db/loyalty`. See the [shared vocabulary](../../../CONTEXT.md)
and [app map](../../../CONTEXT-MAP.md).

## Responsibility and boundaries

Owns channel/viewer point standings, lifetime watch seconds, named counter
definitions and buckets in the MySQL schema selected by `DB_SCHEMA`. It persists decisions made by
Sesame/watchtime producers; it does not decide whether a viewer was watching.
Loyalty module enablement/configuration belongs to Modules, account identity to
Users. The service consumes deltas and watch awards and exposes Ent-backed
RPC reads and synchronous balance/counter management.

## Nomenclature

| Term / identifier | Meaning here |
| --- | --- |
| `user_id` | Channel owner (Twitch broadcaster), except reserved counter namespace 0. |
| `viewer_id` | Twitch chatter; registration as a bot account is not required. |
| Balance / standing | Spendable `points` plus lifetime `watch_seconds` for one channel/viewer. |
| Earned delta | Point and watch-second additions received on `data.loyalty.earned` and its ordered partitions. |
| Watch award | Durable window posting delivered from the Valkey watchtime outbox. |
| Account instance | Users' creation timestamp (`AccountCreatedAt`), separating recreation from stale work. |
| Fence | SQL lifecycle state preventing retired-account events from restoring rows. |
| Counter | Named definition and scope; total value resides here for pooled scopes. |
| Counter entry | Bucket value addressed by owner/name/command/viewer. |
| Scope | `bot`, `channel`, `viewer`, `command`, or `viewer_command`; shared constants are authoritative. |
| `BatchID` | Stable counter-delivery identity, reused on retry. |
| Offset | `last_seq` per counter or earned subject in `loyalty_counter_offsets`, advanced in the same transaction as the writes. |
| Trial promotion | One-time carry of observed decoded/answered totals into registered channel counters. |
| Wager | Atomic settlement adding/removing a stake according to a caller-supplied outcome. |

## Where to start

| File | Role |
| --- | --- |
| [main.go](main.go) | Lifecycle consumers, the ordered counter and earned lane, Valkey watchtime consumer and drain order. |
| [repository/loyalty.go](repository/loyalty.go) | Shared earned and counter aggregation helpers and receipt maintenance. |
| [repository/earned_ordered.go](repository/earned_ordered.go), [earned_persist.go](repository/earned_persist.go) | `ApplyEarnings`: ordered earned batches, account fences and standings writes. |
| [repository/counter_import.go](repository/counter_import.go) | `counter.import`: preview and insert-if-absent of viewer counter values. |
| [repository/queries.go](repository/queries.go) | Balance read/set/add/top and counter management/read APIs. |
| [repository/balance_credit.go](repository/balance_credit.go) | `balance.credit` and `balance.debit`: keyed mutations and replay receipts under the account fence. |
| [repository/counter_entries_page.go](repository/counter_entries_page.go) | `counter.entries`: one page of buckets by value, with the total and a viewer or command search. |
| [repository/transfer.go](repository/transfer.go) | Transactional guarded debit and recipient credit/create. |
| [repository/balance_adjust.go](repository/balance_adjust.go), [wager.go](repository/wager.go) | Resolved-viewer balance adjustment and atomic wager settlement. |
| [repository/balance_reset.go](repository/balance_reset.go) | `balance.reset`: one bulk UPDATE zeroing a channel's points, watch seconds kept. |
| [repository/trial.go](repository/trial.go) | Once-only promotion of trial statistics and lock ordering. |
| [repository/counter_offsets.go](repository/counter_offsets.go) | `ApplyCounters`: Ent offset lock and advance, batch validation, poison isolation. |
| [repository/batches.go](repository/batches.go) | Trial-promotion and bump validation helpers shared by the counter persist path. |
| [repository/counter_persist.go](repository/counter_persist.go) | Trial redirect and recheck, deterministic lock order, retry wrapper. |
| [repository/counter_transaction.go](repository/counter_transaction.go) | Counter transaction: fence locks, offset lock, effects, offset advance. |
| [repository/counter_retention.go](repository/counter_retention.go) | Bounded balance-credit and freeze receipt pruning on `MaintainReceipts`. |
| [repository/stream_sessions.go](repository/stream_sessions.go) | `stream.record` and `stream.list`: one row per stream with bot-measured totals, kept until the account is deleted. Listing returns the newest 200. |
| [repository/counter_fences.go](repository/counter_fences.go), [counter_rows.go](repository/counter_rows.go) | Ent owner fence locks and counter and bucket reads, inserts and bulk upserts in chunks of 500 rows. |
| [repository/watchtime.go](repository/watchtime.go), [watchtime_commit.go](repository/watchtime_commit.go) | Ent operation and viewer receipts, per-chunk award commits and account deletion/recreation. |
| [repository/watchtime_retention.go](repository/watchtime_retention.go) | Monotonic retirement barrier and bounded replay-history pruning. |
| [rpc/rpc.go](rpc/rpc.go) | All `balance.*`, `top.get`, `counter.*` handlers and wire views. |
| [ent/schema/](ent/schema/) | Ent schemas for balances, credits, counters, offsets, account fences, earned receipts, watch history, freezes and snapshots. |
| [repository/schema.go](repository/schema.go) | `MigrateSchema`: on MySQL, balances, counters and counter entries are clustered on their natural key. |

Shared contracts: [loyalty RPC](../../../internal/domain/rpc/loyalty/),
[loyalty events](../../../internal/domain/event/data/loyalty_events.go),
and [internal/watchtime](../../../internal/watchtime/).
Generated Ent code is not the schema source.

## Flow and contracts

- Default RPC prefix is `rpc.loyalty`; balance verbs require a real owner,
  counter verbs can admit the reserved bot namespace `user_id="0"`.
- `balance.credit` and `balance.debit` require a caller-prefixed key and account
  instance. Debit requires sufficient available points and records the outcome
  for replays, including refusals for missing balances or insufficient points.
- Earned events arrive on the same ordered consumer as counters: the legacy subject
  `data.loyalty.earned` plus the partitions from `data.EarnedSubject`.
  `ApplyEarnings` writes the standings and advances the subject's offset in one
  transaction, then the batch is acknowledged. Deleted or replaced account
  instances are skipped under the account fence. RPC reads hit Ent directly, so a
  published delta appears once its batch commits.
- `counter.import` previews or applies imported `viewer` and `viewer_command`
  values. It inserts missing buckets and returns existing values without
  overwriting them. The dashboard requires
  `session.HasOwnerAccess`, which excludes delegates.
- Counters arrive on ordered lanes (`bus.ConsumeOrdered`): the legacy subject
  `data.loyalty.counters` plus eight partitions `data.loyalty.counters.<user_id % 8>`
  (`data.CounterSubject`). A pinned consumer group hands one pod each partition, one
  batch at a time in stream order, up to 128 messages. The batch is acknowledged only
  after `ApplyCounters` commits. Owner 0 hashes to partition 0.
- `loyalty_counter_offsets` holds `last_seq` per subject. One SQL transaction reads the
  row `FOR UPDATE`, skips messages with `seq <= last_seq`, applies the rest, and sets
  `last_seq` to the batch's highest sequence. A redelivery after a lost ack is a no-op.
  Malformed payloads and `ErrInvalidInput` batches are logged and skipped; their
  sequences still advance the offset. Invalid input splits a merged batch to isolate
  the poison message. Transient errors return to the lane for redelivery.
- Sesame publishes with `Nats-Msg-Id = BatchID`, so the stream drops duplicate
  publications inside `bus.DuplicateWindow`. Sesame stops retrying a publication after
  that window; counters lost past it are not recovered.
- `loyalty_counter_receipts` is no longer written or pruned. Old pods read it during
  a rolling update; a follow-up drops it. Balance-credit and earned receipts remain.
- Counters go through Ent in one `client.Tx`, one statement per round trip: shared
  fence read (a missing fence is inserted with `DoNothing` and read again before the
  offset lock), offset creation and `ForUpdate` read, then per table a `ForUpdate`
  read of the touched rows in key order, an insert of the missing rows, and one bulk
  upsert of the new absolute values, the offset update and COMMIT. A steady batch for
  one channel with a counter and a viewer bucket takes about ten round trips; a bot
  batch seven. Saturation and the zero floor are computed in Go from the locked rows,
  so a value at the int64 ceiling stays unchanged and the rest of the batch applies.
  SQLite skips the row locks. Counter names, commands and viewer names are limited to
  64 characters in the Ent schema, not 64 bytes.
- MySQL 1213/1205 retries restart the whole transaction through `pkg/db.RetryTx`.
- Watch awards use a separate Valkey outbox consumer. Each viewer chunk commits
  its receipts and balance credits together. The first chunk creates an incomplete
  operation row with the payload hash; every chunk checks it under the account
  fence, and the last chunk marks it complete. Viewer receipts make retries of
  partially committed awards idempotent; errors leave delivery pending.
- Rolling updates require both versions to recognize incomplete watch awards
  and preserve their viewer receipts during pruning. A pre-chunking consumer can
  acknowledge an incomplete award before all viewers have been paid. When
  crossing that format boundary, stop and drain all handlers and pruning before
  starting the replacement version. Keep unpaid deliveries pending in the outbox.
  Before rolling back across the boundary, finish every incomplete operation
  with the chunk-aware version.
- Sesame calls `stream.record` after it accepts a live-state change. The start row
  keeps the channel counter values of that moment and the end row stores the
  difference. Rows live as long as the account, so never add viewer identity or
  data read from Twitch (title, category, viewer count) to this table.
- An end closes the newest open stream. Twitch can deliver a restarted stream's old
  end after the new start, so an end within three minutes of the newest start closes
  the stream before it when that one is still open and started at most 48 hours and
  three minutes earlier (the longest broadcast plus the same delay). An end never
  reopens or extends a finished stream.
- Redemption counters cover rewards that Bagel runs. Sesame counts each one once
  when it arrives, so a redemption refunded later stays in the total.
- User change/delete events restore or retire account instances using source
  timestamps. Watchtime health and the grouped event lane are readiness checks.

## Invariants and pitfalls

- Keep the two durability paths distinct: earned and counter batches acknowledge
  committed SQL and dedup by stream offset, while watch awards use durable SQL
  posting from the Valkey outbox with lifecycle fences.
- Spend/transfer guards require `points >= amount` in the actual debit statement.
  Transfer credits only in the same transaction. A resolved TargetViewerID allows
  creating the recipient's first balance; legacy login-only calls need an existing
  row. BalanceAdjustViewer can likewise create a resolved target's first standing.
  Wagers settle net stake changes atomically and check insufficient funds/headroom.
- Normalize counter names and command buckets consistently. Existing counter
  scope wins on implicit creation; bucket shape must follow that scope.
- Counter values stay within nonnegative signed-int64 range. Counter wire values
  are decimal JSON strings; balance replies also carry points_exact. Do not narrow
  these to JavaScript Number or the former 2^53 ceiling. Guarded upserts leave
  saturated counter values unchanged without logging a warning and apply the
  other rows in the batch. Transient/uncertain commits retry.
- Migrate through `MigrateSchema`, never `client.Schema.Create` alone: on MySQL the
  balance and counter tables' primary key is the natural key and Ent's `id` is only
  a unique auto-increment column. An auto-increment primary key makes replicas
  writing different channels deadlock or wait. MySQL fence reads rely on READ COMMITTED, where
  an exact-key miss takes no gap lock. Insert the missing fence and read it again
  under lock before applying effects. `MigrateSchema` extends the user key with the receipt hash, snapshot ID or snapshot ID and viewer ID on the three composite tables. It seeds the retention barrier without resetting an existing cutoff.
- Preserve the global lock order: retention barrier, account fence, receipts and
  operations, `counters`, `counter_entries`, then `balances`. Use ascending owner
  and natural key order for multi-row writes. Lifecycle cleanup holds the exclusive
  fence across its deletes.
- For freeze state, lock the account fence, then `loyalty_freezes`, then epochs
  or snapshots, then balances. Cleanup takes the fence and freeze row. Freeze
  and reset skip the account fence, and ordinary watch commits skip the freeze
  row. Read balances in one nonlocking Ent query at READ COMMITTED, then
  bulk-create the frozen rows in chunks within the same transaction.
- Freeze changes publish the `freeze` marker on the `loyalty` invalidation
  scope. Natural expiry is handled by the expiry returned to cache readers.
- Watch chunks take a shared retention barrier lock. Pruning advances the barrier
  with one guarded autocommit update. Counter and earned transactions take shared
  account fences. Watch, lifecycle and trial promotion transactions take exclusive
  account fences; promotion skips a retired account. A batch's negative entry
  bumps apply only to buckets its ascending lock read found, so a bucket created
  after that read is never updated out of lock order.
- Prune watch replay markers only after the same source-window barrier rejects
  replay and is capped below retained unpaid outbox work. Counter offsets are
  never pruned. Plain age-based deletion of watch
  markers is unsafe. Incomplete operation rows survive pruning; a finalized partial
  award returns an error on redelivery rather than acknowledging unpaid viewers.
  Account admission refusing a retired or replaced instance completes an existing
  operation in a committed transaction so normal retention can prune its history.
- Retired-instance events are consumed without resurrecting state; source account
  creation time, not arrival time, determines whether recreation is newer.
- Counter trial promotion is once-only; writes racing promotion recheck and retry
  the rolled-back transaction with redirected totals. Keep system/trial names reserved.

## Focused checks

From repository root:

```sh
go test ./app/db/loyalty ./app/db/loyalty/repository ./app/db/loyalty/rpc
go run -mod=mod entgo.io/ent/cmd/ent generate --feature sql/upsert,sql/lock ./app/db/loyalty/ent/schema
```

Use watchtime/retention tests for durable awards, transfer tests for ledger moves,
and counter offset/range tests for batching; wager, balance-adjustment and
trial tests cover their own concurrency invariants.
MySQL lock tests run only with `MYSQL_TEST_DSN`; Valkey integration
tests skip without `valkey-server`. See each test before selecting infrastructure.
CI regeneration and race checks: [main.yml](../../../.github/workflows/main.yml).
