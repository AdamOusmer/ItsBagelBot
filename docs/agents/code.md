<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved.
     Proprietary. No license granted. See ../../LICENSE.md. -->
# Implementation and tests

- Service code never calls Valkey, or any other backend a shared package owns, directly. Use the shared packages (`pkg/valkey`, `pkg/bus`, `pkg/db`, `pkg/ratelimit` and the rest). No raw client commands or Lua scripts in `app/`.
- If a shared package lacks the operation you need, add it to that package and call it from there. Extend the package; do not work around it.
- Declare things through the existing builders, so timeouts, metrics and identity checks stay in place.
- Before adding a control, config key, save path or helper, find the one that already does the job and extend it. A second switch for the same behavior, a parallel write path or a one-line wrapper around an existing function is a defect.
- Dashboard module config writes send a partial through `Services.PatchModule` (`web/dashboard/services`). Never read a module's configs and write the whole blob back to change one key.
- Export a symbol only when another package imports it, through one path. Go helpers stay unexported until a caller outside the package exists.
- A service owns exactly one MySQL schema. The Elixir ingress (`app/twitch/ingress`) never opens a database connection; it fetches data over NATS request-reply from the owning Go service.
- All database access goes through Ent. Every table is an Ent schema generated with `--feature sql/upsert,sql/lock`; upserts use `OnConflict`, row locks use `ForUpdate`/`ForShare`. No raw SQL strings, `CREATE TABLE` in Go, multi-statement packets or dialect switches in services. `pkg/db` keeps only connection, pool and retry plumbing.
- The firehose JetStream streams (`TWITCH_*`) and their consumers stay on memory storage, including in recovery fixes.
- No defensive scaffolding: no rollback-on-partial-failure loops, guard wrappers or cleanup-on-error unwinds. Let errors propagate to the coarse failure path. Remove such code when touching it.
- No fixed global or per-channel internal capacity caps. Rate limits toward Twitch and outside APIs stay, and outgress and gossip own their buckets. Never change their rates without a stated number.
- Staff view-as sessions have full owner access on the dashboard. Gate owner actions with `session.HasOwnerAccess` (`web/dashboard/platform/session`); use `session.IsSelfSignIn` only for the account holder's own Twitch grant, terms consent or device sign-in, and never check `impersonator_id` directly.
- Viewer identity is the Twitch user id. Chat commands use ids from event data only. Dashboard search may match names and reconcile a stored login on a miss. Add no other login resolution.
- Log what was asked and why it failed: provider, endpoint, query, song, upstream message. Put anything that says who it was for under a person key such as `user_id`, `login` or `account`; `pkg/logger` drops those. Never log chat text or credentials.
- Recipe tokens use a colon (`{cooldown:left}`, `{var:points}`). Variable names are one lowercase word, with no `_`, `:` or `-`.
- Comments are limited to license headers, tool directives, type-bearing JSDoc, and one-line warnings where a wrong edit causes an outage, a security hole, data loss or a cross-service break. Removing comments can expose CodeScene duplication.

## Tests

- Test behavior through exported seams: package API, RPC or HTTP handlers, pipeline `Process`, repositories on SQLite, embedded NATS. No tests whose subject is an unexported helper, except regression tests added with a fix.
- Product policy pins (permission levels, default-enabled state, shipped commands, mirrored Go/TS limits) are contracts. Keep them as one table.
- Valkey-backed tests run only locally (`VALKEY_TEST_ADDR` or a local `valkey-server`).
- Load generators, probes and benchmarks never enter the tree or the image publish matrix.
