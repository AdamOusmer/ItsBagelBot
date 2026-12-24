# Users data service

Agent guide for `app/db/users`. For account activity and Premium see the [shared vocabulary](../../../CONTEXT.md). For ownership see [app map](../../../CONTEXT-MAP.md).

## Responsibility and boundaries

Owns registered broadcaster identity, bot-enable state, preferences, Twitch token
custody, contact email, effective access, promotional grants and dashboard delegation in the MySQL schema selected by `DB_SCHEMA`. It provisions the shared `DATA`
stream and `DATA_DLQ`; Sesame owns Twitch ingress streams. Transactions owns provider HTTP calls
and giveaway campaigns/draws, while Users owns authoritative eligibility/access.
Admin owns staff membership, audit history and aggregate analytics in its own schema.
Modules, Commands and Loyalty own their separate feature records. Users also
owns all desktop device-authorization state and token logic (device grants,
authorization codes, ML-DSA-65 access-token signing); the dashboard owns HTTP
input/CSRF/rate-limiting and forwards to Users over RPC, and the controls
gateway only verifies access tokens and listens for revocation.
Users owns Premium voice eligibility and the monthly audio-token ledger.
Overlays owns account voice settings and OBS links.

## Nomenclature

| Term / identifier | Meaning here |
| --- | --- |
| User / account | Registered Twitch broadcaster; natural primary key is Twitch ID. |
| Username / display name | Login used for lookup/URLs / public label preserving Twitch casing. |
| `is_active` | Bot-enable setting; not recent chat activity. |
| `status` | Stored `free`, `paid`, `vip` access projection; `paid` can include giveaway coverage. |
| `subscription_source` | Access/billing origin such as Tebex, admin or giveaway; not a campaign identity. |
| Subscription reference | Provider recurring identity used to reject stale lifecycle events. |
| `commands_page_hidden` | Inverted visibility flag; false preserves public-page default. |
| `leaderboard_page_hidden` | Inverted visibility flag for the public leaderboard; false preserves public-page default. |
| `songqueue_page_hidden` | Inverted visibility flag for the public song queue page; false preserves public-page default. |
| Account instance / `AccountCreatedAt` | Account creation Unix **microseconds**, distinguishes delete/recreate incarnations. |
| State revision | Monotonic mutation version emitted with user projection/change events. |
| Token / grant | Twitch OAuth token custody; in giveaway files, grant means a Premium interval. |
| Contact email | Real address sealed in `email_enc`; legacy `email` is a synthetic placeholder. |
| Premium grant | Users-owned promotional interval identified by giveaway+award. |
| Staff | Admin-owned active role membership: moderator, admin or owner; distinct from Premium/VIP. |
| Delegation | Single-use invitation leading to scoped access to an owner's dashboard. |
| Preference write | Commit-waiting locale/onboarding/creator-code batching; active intent changes persist immediately through lifecycle CAS. |
| Payment failed | Separate billing condition; does not itself mean access has expired. |
| Device grant | One desktop app authorization: `device_id` (stable across refresh) and `grant_id` identify it; owns the current refresh-token family. |
| Authorization code | Single-use, 60s-lived PKCE code; stored only as a SHA-256 hash. Reuse revokes whatever grant it produced. |
| `controls.revoked.<device_id>` | Core-NATS (non-JetStream) fire-and-forget revocation broadcast; the controls gateway is its only intended consumer. |

## Where to start

| File | Role |
| --- | --- |
| [main.go](main.go) | Mandatory keyset, schema/stream boot, consumers, RPC registration, account analytics reconciliation and expiry sweeps. |
| [repository/users.go](repository/users.go) | Registration, cached safe views, lookup, token custody, account deletion and change/reprojection events. |
| [repository/preferences.go](repository/preferences.go) | Commit-waiting per-user/field coalescing, transactional writes and failure isolation. |
| [repository/contact_email.go](repository/contact_email.go) | Sealed contact-email writes and internal read. |
| [repository/billing.go](repository/billing.go) | Verified billing event ordering/ownership and paid-access expiry. |
| [repository/giveaways.go](repository/giveaways.go) | Full eligible pool, exclusion counts, test-account control, prepare/commit/cancel/expire grants and coverage. |
| [repository/grant_access.go](repository/grant_access.go) | Reconcile/project effective access from committed grant coverage. |
| [repository/users_admin.go](repository/users_admin.go) | Admin directory/statistics, searches and token-reset helpers. |
| [repository/delegations.go](repository/delegations.go) | Invite issuance, one-time consumption and scoped dashboard grants. |
| [rpc/dashboard.go](rpc/dashboard.go), [admin.go](rpc/admin.go) | User-facing setup/settings/state and admin account operations. |
| [../../../internal/adminauth/](../../../internal/adminauth/) | Trusted Admin RPC client for role checks, current staff eligibility and audit writes. |
| [rpc/billing.go](rpc/billing.go), [giveaways.go](rpc/giveaways.go) | Internal access application/eligibility/grant RPCs and invalidations. |
| [rpc/tokens.go](rpc/tokens.go), [email.go](rpc/email.go), [projection.go](rpc/projection.go), [counts.go](rpc/counts.go), [delegation.go](rpc/delegation.go) | Scoped read/custody/delegation endpoints. |
| [rpc/bot_token.go](rpc/bot_token.go) | Bot OAuth grant validation for the dedicated bot-token save path. |
| [rpc/budgets.go](rpc/budgets.go) | Explicit deadlines protected by tests. |
| [rpc/deviceauth.go](rpc/deviceauth.go) | Desktop device-authorization RPCs (`rpc.dashboard.device.*`); OAuth-error mapping for the token endpoint. |
| [repository/deviceauth_codes.go](repository/deviceauth_codes.go), [deviceauth_refresh.go](repository/deviceauth_refresh.go), [deviceauth_grants.go](repository/deviceauth_grants.go), [deviceauth_cleanup.go](repository/deviceauth_cleanup.go) | Code issuance/exchange, refresh rotation with reuse detection, grant listing/revocation, and the expired-code/stale-grant sweep. |
| [repository/marketing_token.go](repository/marketing_token.go), [suppression.go](repository/suppression.go), [rpc/marketing.go](rpc/marketing.go) | Unsubscribe token (`v1.<user>.<account micros>.marketing.<mac>`, keyed by the marketing address HMAC keyset), token get/set under `rpc.dashboard.marketing_token_*`, address suppression (`email_suppression` keeps only HMACs and survives erasure) and the paged consented audience under `rpc.internal.users.marketing.*`. |
| [repository/campaigns.go](repository/campaigns.go), [campaign_sends.go](repository/campaign_sends.go), [rpc/campaigns.go](rpc/campaigns.go), [campaign/](campaign/) | Marketing campaigns and per-recipient sends. Admin verbs under `rpc.admin.marketing.*` (approve is owner only, content is frozen after approval); `rpc.internal.users.marketing.delivery` records Resend webhook outcomes and never regresses a status. The `campaign` worker runs only when `RESEND_MARKETING_API`, `RESEND_MARKETING_FROM` and `DASHBOARD_ORIGIN` are set: one replica holds a per-campaign lease, rechecks consent and suppression right before every send, paces at 5 per second and honours Retry-After. A send row is claimed before sending and the Resend idempotency key is `mkt-<campaign>-<user>`, so a retry never double-sends. |
| [repository/voice.go](repository/voice.go), [rpc/voice.go](rpc/voice.go) | Voice allowance reads, idempotent recording and receipt cleanup. |
| [tokensign/tokensign.go](tokensign/tokensign.go) | ML-DSA-65 access-token signing/verification (`v2.<payload>.<sig>`), keyed by `kid`; the seed is 32 bytes. |
| [ent/schema/](ent/schema/) | User, Tokens, PremiumGrant, Delegation, LifecycleErasure, DeviceGrant, AuthorizationCode, AdminAuditDelivery, VoiceUsage, VoiceUsageReceipt, MarketingCampaign and MarketingSend definitions. |

Shared contracts: [Users RPC](../../../internal/domain/rpc/users/),
[billing RPC](../../../internal/domain/rpc/billing/),
[projection RPC](../../../internal/domain/rpc/projection/),
[data events](../../../internal/domain/event/data/data_events.go),
[cache invalidations](../../../internal/domain/invalidate/).
Edit schemas rather than generated Ent code.

## Flow and contracts

- Dashboard defaults to `rpc.dashboard.*`; admin accounts to
  `rpc.admin.user.*`. Admin owns the `.auth` and `.audit` surfaces; Users
  asks Admin to authorize every staff account operation.
  Desktop device authorization sits at `rpc.dashboard.device.*`
  (`create_code`, `exchange`, `refresh`, `list`, `revoke`, `revoke_all`) under
  the same wildcard export.
- Registration persists identity immediately; contact-email capture is a separate
  best-effort step. Sensitive token/email reads use internal RPCs, not projections.
- Locale/onboarded/creator-code preferences coalesce
  per user/field over 3 ms, bounded by 256 rows and 256 KiB of estimated statement
  bytes. Each user gets one merged UPDATE per group. Success means committed;
  superseded callers share its committed outcome, with fallback to the previous
  same-key write when the winner fails with an attributable error. Queue wait,
  transaction and independent publication budgets are 250 ms, one second and
  250 ms, totaling 1.5 seconds below the three-second dashboard deadline.
  Failed groups isolate invalid writes. Dashboard/admin active changes use SetActiveNow and persist
  immediately, as do status, banned state, tokens and commands-page visibility.
- Committed mutations publish full `data.users.changed`; broadcasts invalidate
  each instance's local safe-view cache. Grouped reprojection requests replay
  persisted account state for downstream rebuilding.
- Deletion publishes `data.users.deleted` with account instance and deletion time after deleting the
  owning account/token rows; feature services perform their own eventual cleanup.
- Deletion first writes `erasures/<id>-<accountCreatedAt>` to the R2 erasure
  ledger (`ERASURE_R2_*`) and fails if that write fails, then revokes Twitch
  tokens. `ReplayErasures` (boot + every 15m) re-deletes any account a database
  restore brought back across all chunks before resending `data.users.deleted`
  for absent accounts whose `LifecycleErasure.deleted_published_at` is unset,
  even after lifecycle acknowledgments complete. Successful publication sets
  that timestamp; unpublished markers cannot be pruned. Restore recovery has no age limit. The ledger
  lives outside MySQL so it survives losing it.
- Transactions calls `rpc.internal.billing.apply` and Users' internal
  giveaway prefix for eligibility, coverage and grant lifecycle. `main.go` holds
  subject overrides, token/email/count reads and the projection subject.
- Billing receipts are retained for the account's lifetime, with no scheduled
  expiry. They contain only the provider event ID and creation time, with no user
  ID or account association, so account erasure retains these event-only replay
  receipts indefinitely.
- Voice usage accumulates per account and allowance window. VIP, and any plan
  without a renewal date, uses the calendar month in UTC. Other plans use the
  month ending at `subscription_expires_at`, so a subscriber's minutes reset on
  their renewal day; the window key is that cycle's start date.
  The owner-only dashboard verbs `voice_get` and `voice_safety` require
  matching actor and broadcaster IDs. `voice_safety` reads the channel's TTS
  pause deadline from Valkey (`pkg/valkey` `SpeechSafety`). Under `rpc.internal.users.voice.*`, `check` returns
  quota and `record` records usage idempotently. A check reads the balance
  without reserving it, so concurrent checks can overshoot by in-flight usage.
  A replay returns the stored plan, reason and usage for the request ID.
  The ledger accepts at most 3,000 audio tokens or 120,000 milliseconds
  per record. After the 40-day receipt retention period, replaying that
  request ID counts as new usage. Account erasure cascades to usage and receipts.
- Users emits `data.users.banned` for Overlays
  to revoke the configured link. Projector's account snapshot carries the
  voice plan for OBS eligibility checks.
- Banned and inactive accounts receive zero cloud voice minutes. A committed
  giveaway covering the current time raises an admin grant from 30 to 60 minutes.
  Lapsed subscriptions intentionally keep their voice minutes until the expiry
  sweep updates the plan, with a 24-hour grace period for Tebex. Successful
  allowance replies include a `reason` of `banned`, `inactive`, `no_plan` or `ok`.

Lifecycle authority: `repository/lifecycle.go` owns immediate intent, independent bot moderation/grant facts, admission generations, incident suppression, bounded recovery and indexed due replay. `lifecycle_projection_pending` persists publication failures without changing read revision on acknowledgment. Legacy seeds run 200 per due pass and unknown access stays degraded. `LifecycleErasure` retains incarnation-fenced cleanup after deletion; completed markers expire after seven days only once the deletion event has been published.

Device authorization: `CreateDeviceAuthorizationCode`/`ExchangeDeviceCode` redeem a
single-use code atomically (conditional `UPDATE ... WHERE consumed_at IS NULL`,
same optimistic-concurrency shape as `delegations.go`); redeeming an
already-consumed code revokes whatever grant it produced, win or lose the
race. `RefreshDeviceGrant` rotates the refresh token on every use and keeps
one prior hash; presenting that prior hash inside a 10s grace window is a
quiet `invalid_grant` (covers a concurrent retry), presenting it after the
grace window revokes the whole grant. `RevokeAllDeviceGrants` is the single
path shared by the dashboard's `revoke_all` RPC, `SetBanned(true)` and
`Delete`/erasure; a revoke commits in MySQL first and then best-effort
publishes core NATS `controls.revoked.<device_id>` per device — a failed
publish is logged, never un-revokes. Only `ExchangeDeviceCode`/`RefreshDeviceGrant`
need the ML-DSA-65 signer; a missing/invalid `DEVICE_AUTH_SIGNING_KEY` fails
just those two closed and leaves the rest of the RPC surface (and the rest of
Users) running.

## Invariants and pitfalls

- Do not equate `status="paid"` with a recurring Tebex subscription. VIP is
  permanent access; promotional intervals preserve independent billing identity.
- Grant coverage is committed and half-open (`start <= now < end`). Award identity
  `(giveaway_id, award_id)` is globally unique across Users, preventing delivery to
  a second account on retry. Intervals use UTC microsecond precision.
- Eligibility comes from the complete Users snapshot, not a paged admin list:
  banned/inactive/not-onboarded/test/VIP/current-staff exclusions, with pending
  active/onboarding preference values overlaid. Current staff membership comes from
  Admin over trusted internal RPC; unavailable membership fails the pool read.
  Former staff can be eligible. Test-account flag changes commit atomically with an
  audit-delivery intent; startup and periodic delivery retry the same operation ID
  until Admin confirms it, even if the original staff member has since been revoked.
- Every user update increments state revision through the schema hook. Keep
  `ent/runtime` imported and propagate instance/revision with events/projections.
- Billing apply compares provider event time and recurring reference; old
  subscription cancellation must not revoke a newer agreement or VIP/admin access.
  Attributable declined renewals carry a separate payment-failed condition.
- The dedicated bot_token_set flow skips staff membership gating but verifies
  configured TWITCH_BOT_USER_ID against caller, target, Twitch-validated token
  owner and required bot/chat scopes. Never broaden it to arbitrary account grants.
- The bot account also signs in to the dashboard as a streamer. The repository
  refuses every other write or deletion of its Twitch grant (`GuardBotGrant`):
  `grant_save` succeeds without storing the token, and account deletion, staff
  token changes and resets are refused. Only `bot_token_set` and the outgress
  refresh (`rpc.internal.tokens.save`) set `TokenWrite.AllowBot`.
- Tokens and email are AEAD-sealed with owner binding. Unknown OAuth expiry is
  treated as expired by downstream token readers; never assume valid forever.
- Login collisions after Twitch renames are possible: username index is not
  unique and lookup selects the most recently updated matching row.
- Staff hierarchy is an Admin authorization boundary; Users must recheck the
  persisted active role through Admin and never trust a client-supplied role. Delegation invites are single use.
- Subscription sweeps default to 5 minutes with 24-hour Tebex grace; Premium-grant
  sweeps run independently at 30 seconds. Each replica runs its own periodic sweeps.

## Focused checks

From repository root:

```sh
go test ./app/db/users/repository ./app/db/users/rpc ./app/db/users/tokensign
go run -mod=mod entgo.io/ent/cmd/ent generate --feature sql/upsert,sql/lock ./app/db/users/ent/schema
```

Choose preference tests for batching, giveaways tests for eligibility/access,
watchtime_lifecycle tests for instance metadata, and contact-email/admin tests
for custody/roles; bot-token tests protect its dedicated identity/scopes gate.
Dashboard commands-page integration tests cover visibility and
invalidation. `deviceauth_test.go` covers the device-authorization business
rules (replay/grace/revocation/erasure) on sqlite; `deviceauth_mysql_test.go`
proves no double-spend under real concurrent exchange/refresh against MySQL
(needs `MYSQL_TEST_DSN`, otherwise skipped); `tokensign` has a fixed-vector
test pinned against `scratchpad/token-test-vector.json`. CI regeneration/race
checks: [main.yml](../../../.github/workflows/main.yml).
