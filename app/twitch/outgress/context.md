# Twitch outgress context

Agent guide for Twitch delivery and API execution. For unfamiliar terms see [shared language](../../../CONTEXT.md). For ownership see [app map](../../../CONTEXT-MAP.md).

## Purpose and boundary

Outgress consumes described Twitch actions and executes authenticated Helix calls.
It owns Twitch token use/refresh coordination, EventSub enrollment, API quotas,
chat delivery, channel-point reward RPCs, stream details and chatter-list RPCs.
It also holds the Twitch extension's secret and checks the viewer tokens and Bits
receipts that the controls gateway receives.
Sesame decides command behavior; ingress owns the Conduit sockets. Outgress reads
the pinned Conduit ID from `TWITCH_CONDUIT_ID` and tokens through the token-owning service.
It holds no authoritative account/module/command MySQL persistence.
Moderation actions use the same typed request path as other Sesame outputs;
there is no separate moderation journal or action adapter.

## Local nomenclature

- **Outgress message:** typed request in the shared `outgress.Message` contract.
- **Premium/standard lane:** retained incoming priority for ordinary output.
- **System lane:** control jobs such as enrollment and stream status, with a
  longer lifetime/retry budget than perishable viewer-facing chat.
- **Identity (`As`):** app, bot or broadcaster credentials used for an API call;
  the target broadcaster and the credential owner need not be the same account.
- **Grant:** OAuth permission/token relationship; fresh-token rejection can still
  be a permanent scope/moderator/identity failure.
- **Channel registry:** cached broadcaster delivery/enrollment metadata and pause
  control, not the authoritative account table.
- **Fleet budget** tracks shared API and send capacity in JetStream through [pkg/ratelimit](../../../pkg/ratelimit/).
- **Batch:** ordered child actions with progress checkpoints; not broker batching.
- **Trial origin:** durable marker that refuses observed-channel outputs before
  their external effects, including batch children.

## Code navigation

| Change | Read first |
| --- | --- |
| Streams, workers, dependencies | [main.go](main.go), [internal/config/config.go](internal/config/config.go) |
| Admission and dispatch | [internal/worker/dispatch.go](internal/worker/dispatch.go): `Process`, `processPayload`; [actions.go](internal/worker/actions.go): `buildActions` |
| API result/retry classification | [internal/worker/execute.go](internal/worker/execute.go): `execute`, `helixResult` |
| Chat, announcements, pins, slash output | [internal/worker/chat.go](internal/worker/chat.go), [pin.go](internal/worker/pin.go), [chat_registry.go](internal/worker/chat_registry.go) |
| Token identity and refresh | [internal/twitch/token.go](internal/twitch/token.go), [broadcaster.go](internal/twitch/broadcaster.go), [internal/tokenstore/tokenstore.go](internal/tokenstore/tokenstore.go), [token_lease.go](token_lease.go) |
| Fleet send coordination | [coordination.go](coordination.go), [internal/worker/buckets.go](internal/worker/buckets.go), [shared ratelimit](../../../pkg/ratelimit) |
| Batches and checkpoints | [internal/worker/batch.go](internal/worker/batch.go), [batch_valkey.go](internal/worker/batch_valkey.go), [batch_jetstream.go](internal/worker/batch_jetstream.go) |
| Enrollment, stream facts, authorization | [internal/worker/eventsub.go](internal/worker/eventsub.go), [streamstatus.go](internal/worker/streamstatus.go), [authz.go](internal/worker/authz.go), [reauth.go](internal/worker/reauth.go), [identity.go](internal/worker/identity.go) (`user.update` rename sync) |
| Channel registry/invalidation | [internal/channels/registry.go](internal/channels/registry.go), [pause_jetstream.go](internal/channels/pause_jetstream.go) |
| Management/read RPCs | [rpc/manage.go](rpc/manage.go), [rpc/channelpoints.go](rpc/channelpoints.go), [rpc/streaminfo.go](rpc/streaminfo.go), [rpc/chatters.go](rpc/chatters.go), [rpc/trials.go](rpc/trials.go) |
| Twitch extension tokens and Bits receipts | [rpc/extension.go](rpc/extension.go), [internal/twitch/extension.go](internal/twitch/extension.go), [spec](../../../docs/specs/stream-pet.md) |
| Clip completion and facts | [internal/worker/clip.go](internal/worker/clip.go), [clip_verify.go](internal/worker/clip_verify.go) |

## Inputs, output and ownership

[Shared messages](../../../internal/domain/outgress/message.go) declare action type,
broadcaster, sender identity, route/body and trial origin. Workers fill declared
route defaults and dispatch through an immutable [action registry](internal/action).
Default subjects are `twitch.outgress.{premium,standard,system}`.
`main` provisions chat and system streams before consumers;
chat retention is 60 seconds, system retention five minutes ([streams.go](../../../pkg/bus/streams.go)). Chat failures use
one-second paced retries with three redeliveries; control jobs have a longer budget.
Stream migration order prevents overlapping subjects while narrowing old streams.

NATS bus publication and authenticated RPC use separate connections. RPC prefix
is normally `rpc.outgress`; trial subscription calls are separately wired.
Stream events and authorization-status subjects feed background system behavior.
Chatter reads check the watch-window generation/live session before paging Helix;
stream-info reads fill projected facts. Preserve these admission checks.

Twitch client selects the declared identity, resolves/refreshed credentials and
executes within fleet rate budgets. Registry invalidation updates cached channel
metadata. Optional Valkey startup does not promise every dependent operation can
continue safely without Valkey: examine each action's fallback/fail-closed contract.

Clip creation is a compound flow: parse the accepted clip ID, send the chat
reply, publish `data.twitch.clip.created`, then schedule asynchronous
publish verification. The fact precedes that verification in current code; do
not assume it proves the clip is already fully published. A chat-reply failure
currently returns before fact publication.

## Invariants and pitfalls

- `rejectTrialOutput` blocks durable `Origin=trial` requests before dispatch,
  including batches. It intentionally performs no per-send Valkey membership
  lookup; tagged origin is the current executor boundary.
- API 429/5xx produce retryable errors. Permanent 4xx are dropped; 401/403 after
  token refresh require reauthorization/moderator correction, not repeated sends.
- The stored login decides what a broadcaster source refreshes: when the users
  service answers that none exists, the source forgets its refresh token until the
  person signs in again. A failed load forgets nothing, and only a source with a
  configured seed keeps its own copy. A login renewed during a refresh is kept: the
  result is dropped when the store holds another refresh token than the one sent
  to Twitch.
- A revoked chat subscription names the bot in `user_id` and never changes the
  streamer's grant health. When the bot's own authorization is withdrawn
  (`authorization_revoked`, `user_removed`) the channel is marked failing and the
  unhealthy sweep enrolls it again; `chat_user_banned` still records the ban.
- Deleting an account sends no disable job: the erasure record removes the
  subscriptions, so a refused deletion leaves them in place. The removal holds the
  enroll lock. When no newer account of the same person exists, it removes every
  subscription of that broadcaster on our conduit, including the stream, update and
  raid ones that are never recorded as owned. When a newer account exists, it removes
  only the recorded IDs and keeps every ID that account has recorded as its own.
- Shoutouts, raids, whispers and role changes share one cache of target user IDs.
  Normalize the login once, then use that value both in the `login:` key and in the
  Twitch request.
- Outgoing floor checking lives in Sesame; this executor has no shared
  `replysafety` package or final generic-Helix text guard. Account for that actual
  boundary when adding new producers or completion replies.
- A line this executor writes itself (clip link, clip failure notice, title or
  game confirmation, scope notice) carries the admission of the message that
  caused it. An empty admission is refused once the channel's generation passes 1.
- A reward change with `reset_on_stream_end` reads the reward before every attempt,
  redeliveries included. A field is saved again only when its live value is neither
  the saved original nor a value a recipe set or tried, because Twitch can apply an
  unanswered change after that read. An attempt joins the snapshot (`tried`) only
  after the rate limiter admits it, and before it is sent. A success or a refusal
  removes it; one without an answer stays until its redelivery succeeds or the
  stream ends. The restore leaves a field alone when a person gave it any other
  value. A snapshot without `set` goes back whole.
- Rate limits are fleet-coordinated; do not replace them with independent pod
  counters or assume one chat rate bucket covers every Helix endpoint.
- A batch saves its position before it sends a child, so a child that fails is not
  sent again: a repeated chat line, clip, raid or poll would be a second one. A child
  that sets or settles the same thing however often it is sent (`retriesSafely`:
  redemptions, rewards, title, game and tags changes, branded content, bans and other
  moderation, roles, chat modes, ending a poll, prediction or raid) saves the position
  after Twitch answers. A failure repeats it, and the children after it wait, so chat
  does not announce it early. Changing this order can repeat external side effects
  during redelivery.
- Nothing in this repository scores incoming chat. There is no
  `OUTGRESS_AUTOMOD_ENABLED` setting, moderation action stream or journal
  claim/result protocol; do not document those as existing guarantees.
- Enrollment includes `channel.chat.message_delete`,
  `channel.chat.clear_user_messages` and `channel.chat.clear` for the Chatbox
  overlay ([eventsub.go](internal/twitch/eventsub.go)).
- Do not infer replay safety from publication UUIDs; current bus contracts matter.
- Service health is probed by Sesame for the Twitch vertical; maintain health
  token `outgress` compatibility when touching names or health RPCs.

## Local verification

Run Go commands from the repository root:

```sh
go test ./app/twitch/outgress/...
go test ./app/twitch/outgress/internal/worker -run 'Trial|Batch|Stream'
go test ./app/twitch/outgress/rpc
```

Integration fixtures may require a disposable Valkey/NATS process; inspect their
skip conditions and avoid treating missing dependencies as a passing integration.
`go run ./app/twitch/outgress` requires configured NATS, token RPCs and Twitch
credentials and may execute pending actions; use isolated development services.
