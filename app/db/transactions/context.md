# Transactions data service

Agent guide for `app/db/transactions`. For Premium versus Tebex subscription see the [shared vocabulary](../../../CONTEXT.md). For ownership see [app map](../../../CONTEXT-MAP.md).

## Responsibility and boundaries

Owns verified Tebex webhook audit records, checkout coordination and the durable
giveaway workflow in the MySQL schema selected by `DB_SCHEMA`. Tebex is merchant of record; this app
does not hold the Tebex payment ledger. It does keep a Ko-fi payment ledger (amount, currency,
type, time; no donor name, email or message) for admin revenue analytics. Users owns billing/access application, account
eligibility and promotional Premium grants. This service reaches Users through
RPC and never opens Users' database. Notifications stores in-app notices; Resend
delivers emails through the app's mail adapter.

## Nomenclature

| Term / identifier | Meaning here |
| --- | --- |
| Webhook event | Verified provider message identified by Tebex event ID. |
| Webhook audit status | `processed`, `failed`, `ignored`, `validation`; delivery outcome record. |
| Basket | Tebex checkout session, created by `.basket_create` RPC. |
| Gift | Paid Premium purchase for another account, distinct from a giveaway award. |
| Campaign / `Giveaway` | Admin configuration and lifecycle: draft → frozen → drawn. |
| Frozen pool | Persisted candidate membership/evidence approved before drawing. |
| Inclusion | Admin add-back of a Users-excluded account to a draft pool; banned accounts cannot be added back. The reason stays on the frozen row. |
| Draw | Persisted secure random selection, algorithm version and pool digest. |
| Award | Durable obligation to a selected winner; selection does not mean delivery. |
| Fulfillment plan | Immutable exact award interval/rule preserved across retries. |
| Billing operation | Durable intent and evidence for provider renewal protection. |
| Agreement / recurring reference | Tebex subscription identity and inspected provider snapshot. |
| Outbox | Durable fulfillment/email work claimed by leased workers. |
| User lease | Shared serialization around one account's checkout/award workflow. |
| Alert / `needs_review` | Recorded uncertainty requiring recovery/review; award remains owed. |

## Where to start

| File | Role |
| --- | --- |
| [main.go](main.go) | Boot, optional checkout/mailer, giveaway dispatcher and HTTP/TLS server. |
| [web/server.go](web/server.go) | HTTP verification/dispatch, synchronous billing apply, audit and gift callback. |
| [web/signature.go](web/signature.go), [tebexevent.go](web/tebexevent.go) | Signature check and provider event classification/parsing. |
| [repository/transactions.go](repository/transactions.go) | Immediate webhook audit insert/update, the billing-history check and the events recorded for one transaction; this repository is only the webhook log. |
| [rpc/checkout.go](rpc/checkout.go) | Basket creation, recipient validation and fail-closed coverage/award guard. |
| [rpc/billing.go](rpc/billing.go), [giftnotify.go](rpc/giftnotify.go) | Users billing application and best-effort gift notifications/email. |
| [rpc/giveaways.go](rpc/giveaways.go), [giveaways_campaign.go](rpc/giveaways_campaign.go) | Admin/user views, authorization, preview/freeze/draw/retry. |
| [rpc/giveaways_inclusion.go](rpc/giveaways_inclusion.go) | Draft-only add-back and removal of excluded accounts. |
| [rpc/giveaways_users.go](rpc/giveaways_users.go) | RPC adapter for Users eligibility, coverage and grants. |
| [rpc/premium_grant_email.go](rpc/premium_grant_email.go) | Admin-only `rpc.admin.premium.grant_email`: emails a user about a console paid grant. |
| [giveaway/store.go](giveaway/store.go), [draw.go](giveaway/draw.go) | Transactional campaign/draw/outbox persistence and random/calendar primitives. |
| [giveaway/engine.go](giveaway/engine.go), [worker.go](giveaway/worker.go), [planning.go](giveaway/planning.go) | Dispatch/recovery, provider protection before grant commit and immutable interval plan. |
| [giveaway/billing.go](giveaway/billing.go), [reconcile.go](giveaway/reconcile.go) | Billing intent and provider reconciliation evidence/alerts. |
| [giveaway/engine_email.go](giveaway/engine_email.go), [mail/](mail/) | Durable award emails, prepared messages and provider delivery/templates. |
| [agreements/](agreements/) | Periodic cancellation of agreements whose account is banned or deleted. |
| [tebex/](tebex/) | Headless basket APIs and separate checkout/recurring provider adapters. |
| [kofi/](kofi/), [web/kofi.go](web/kofi.go) | Ko-fi webhook parse/token check, ledger window summary and the `/kofi` handler. |
| [repository/donations.go](repository/donations.go), [rpc/donations.go](rpc/donations.go) | Ko-fi ledger rows and admin-only `rpc.admin.premium.donations` summary. |
| [giveaways.go](giveaways.go) | Runtime adapters and billing-event-to-award incident alerts. |
| [ent/schema/](ent/schema/) | Webhook, campaign, candidate, inclusion, draw, award, plan, lease, outbox, email, agreement and alert entities. |

Contracts: [transactions](../../../internal/domain/rpc/transactions/),
[giveaways](../../../internal/domain/rpc/giveaways/),
[Users grants](../../../internal/domain/rpc/users/giveaways.go),
and [billing](../../../internal/domain/rpc/billing/). Other Ent files are generated.

## Flow and contracts

- HTTP POST `/tebex` or `/webhooks/tebex` (optional trailing slash) verifies a
  bounded body before parsing. GET aliases are inbound Tebex reachability checks.
- Accepted billing events synchronously call Users. Application failure makes
  Tebex retry; webhook audit records can update for the same event identity.
  Gift notification failures are best-effort after entitlement application.
- A purchase, renewal or trial start is ignored when the webhook log already holds a
  refund of the same transaction, or a dispute of it that was opened or lost and not
  won. A renewal that does not name its own payment (`last_payment` is missing or still
  shows the first payment) is not checked against the first one. A won dispute
  restores access unless that transaction was refunded. Every recorded delivery
  counts, including one whose Users call failed. A failed read of the log answers
  500, so Tebex retries. A refund or won dispute dated at or after the end of the
  period its payment covered is ignored, so refunding an earlier month keeps the month
  that is paid now. On a refund, or an opened or lost dispute, the period of that payment
  never ends earlier than one month after the payment was created, whatever product
  expiry the event carries. An opened or lost dispute reaches Users whatever month it is
  for.
- Every billing event is logged as `failed` before it is applied and becomes `processed`
  afterwards, so a return or purchase that is still being retried already counts.
  Logging never changes a row that already exists.
- A payment event that starts, renews or returns a period stores the end of it in
  `covers_until` and its agreement in `recurring_reference`. When a payment is returned or
  an agreement ends, the latest end among the user's other payments goes to Users as
  `other_paid_until`. Returned payments and ended agreements do not count, except a payment
  whose dispute was won after its agreement ended. `other_paid_known` is false while a payment of the last month
  has no recorded period; Users then uses its own stored plan instead. It does the same
  when its last event is missing from `counted_events`, the log rows that were read.
- One-time purchases (gifts included) of one account stack: ordered by event date, each
  starts when the previous one ends, or on its own date when nothing runs
  (`web/stacking.go`). The end is recomputed from the log for every event, so retries and
  delivery order do not matter, and returning one purchase takes only its own time away. A
  refund dated after the purchase's own period changes nothing. A purchase does not stack
  on an agreement, VIP or a giveaway.
- An event of an agreement sends the later of its own end and the end of the one-time
  purchases. A cancellation whose month was returned sends the end of the other payments. A
  cancellation request or withdrawal is ignored when the log has a newer one or the end of
  that agreement.
- Every event carries `agreement` (`web/agreements.go`): the newest agreement in the log that
  has not ended, whether its cancellation is pending and whether its last payment failed.
  Users stores that state whatever payment the event is about, so delivery order does not
  change it.
- After every event, also an ignored one, Transactions reads the log again and sends the action
  `settle`: the end of everything still paid, the date of the newest purchase still paid and
  the state of the agreement. It repeats this while other events are being logged. Users must
  know this action before Transactions sends it, so release Users first.
- A purchase or renewal that arrives after its agreement ended is ignored.
- `agreements.Sweeper` cancels the Tebex agreement of banned and deleted accounts at boot
  and every 15 minutes, so a failed attempt is repeated. It reads agreements without an
  ended event from the webhook log and asks Users for the account. An account counts as
  deleted when Users has an erasure record newer than the agreement, also when the same
  person has registered again. The running agreement of a missing account without such a
  record is logged as an error. Users prunes those records 7 days after the
  erasure completes. Cancelling needs the `TEBEX_CHECKOUT_*` credentials and is not gated
  by `TEBEX_CHECKOUT_MUTATIONS_ENABLED`, which covers giveaway pauses. An unban does not
  bring the agreement back.
- When Users no longer knows the account, events other than a purchase or renewal are
  recorded as `processed`, so Tebex stops retrying them. A charge stays `failed`.- HTTP POST `/kofi` or `/webhooks/kofi` takes Ko-fi's form `data` JSON, checks
  `KOFI_VERIFICATION_TOKEN` and stores one row per `kofi_transaction_id`; redeliveries
  are no-ops and Ko-fi's settings-page test id is acknowledged without a row. Tokens
  under 16 characters count as unconfigured. Events older than `kofi.MaxEventAge` or
  more than 10 minutes in the future are acknowledged and ignored, so a captured payload
  cannot be replayed into the ledger later. Unknown
  types are acknowledged and logged; an authenticated payload that fails validation
  logs at error level with the failing field, since that payment is not counted.
- Default checkout prefix `rpc.transactions` exposes `.basket_create`.
  Missing webstore token/package ID disables checkout while webhook handling runs.
- Free trial: Tebex sets trials per package, so `TEBEX_TRIAL_PACKAGE_ID` names the
  monthly package with the trial enabled (it may equal `TEBEX_PACKAGE_ID`); unset
  means the dashboard offers no trial. The Tebex webhook endpoint must have the
  `recurring-payment.trial.*` types ticked, or trial events never arrive. A monthly
  basket uses it only when the account has no `processed` webhook row, and
  `.trial_offer` gives the dashboard the same answer. An eligibility read failure
  refuses the basket. `transactionsrpc.TrialDays` must match the package's trial length.
  Tebex lists `recurring-payment.trial.*` in its panel but does not document the
  payloads; a trial event without attributable payment is audited as `ignored`.
- Giveaway preview/freeze obtains the full authoritative Users pool. Draw persists
  selected awards and outbox intent transactionally. RPC subjects come from the
  shared giveaways contract constants, not hand-built dashboard subjects.
- Dispatcher claims durable work, plans coverage, prepares the Users grant,
  verifies/protects recurring billing when needed, then commits the grant.
  Emails distinguish winner selection from confirmed fulfillment and render
  locale-aware copy using the Users contact-email/coverage locale.

## Invariants and pitfalls

- Preserve request/draw/award identities and leases on retries. Winners are
  unique within one campaign and may win a different campaign later.
- Draw uses `crypto/rand` partial Fisher-Yates without replacement; do not fall
  back to a PRNG on failure. Winner count cannot exceed the eligible pool.
- Prize duration is 1–12 months. Provider and promotional interval rules are
  separately versioned; do not replace calendar logic with `30*24*time.Hour`.
- Saved fulfillment plans cannot be silently recalculated when coverage changes.
  Ambiguous provider state/legacy plans become review obligations.
- Gate configuration is in [giveaway/config.go](giveaway/config.go): new awards,
  promotional grants, verified provider rule and provider mutations are independent.
  Disabling new awards must leave recovery/monitoring of selected obligations alive.
- Checkout guard checks future coverage and undelivered awards (`selected`, `preparing`,
  `needs_review`) under the user lease; unavailable/uncertain dependencies fail closed,
  preventing duplicate purchases. A `scheduled` or `active` award blocks only through its
  Users grant, which is committed before the award becomes `scheduled` and is deleted with
  the account.
  When Users still stores a recurring reference without coverage, it asks Tebex and
  refuses while that agreement renews. An agreement that ended or will not renew never
  blocks, and neither does one that Tebex does not know (404,
  `tebex.ErrAgreementNotFound`). Any other failed lookup refuses the checkout. Without
  the `TEBEX_CHECKOUT_*` credentials this lookup is skipped.
- Users billing fields and promotional grants are separate: provider cancellation
  must not erase independently committed giveaway access or permanent VIP access.
- Attributable payment.declined renewals become payment-failed billing events;
  inspect `billingWorkFor`/`declinedRenewal` before treating all declined payments alike.
  They and ended agreements reach Users with the event time as `expires_at`, which
  Users compares with the stored expiry when no recurring reference is stored.
- Only `recurring-payment.ended` ends an agreement. Refunds and disputes also reach Users
  as a revoke, but with `agreement_continues`, so Users ends the plan and keeps the
  recurring reference.
- Do not add outbound Tebex probes to health routes. TLS uses both cert/key env
  paths or neither; missing Resend credentials disable email, not in-app notices.

## Focused checks

From repository root:

```sh
go test ./app/db/transactions ./app/db/transactions/repository ./app/db/transactions/web ./app/db/transactions/rpc ./app/db/transactions/giveaway ./app/db/transactions/tebex ./app/db/transactions/mail
go run -mod=mod entgo.io/ent/cmd/ent generate --feature sql/upsert,sql/lock ./app/db/transactions/ent/schema
```

Choose webhook tests for signatures/retry, checkout tests for guarded purchase,
draw/store tests for selection idempotency, worker/engine/reconcile tests for award
recovery, and prepared/mail tests for delivery. CI regeneration/race checks:
[main.yml](../../../.github/workflows/main.yml). Tests do not establish live provider
semantics; launch gates are the explicit runtime authority.
