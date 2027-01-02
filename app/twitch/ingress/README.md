<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved.
     Proprietary. No license granted. See LICENSE.md. -->
# Twitch Ingress

Elixir/BEAM service that owns the Twitch EventSub **Conduit** and its WebSocket shards, filters incoming payloads,
and forwards normalized events to NATS. Design rationale: [ADR 0005](../../../web/docs/src/content/docs/adr/0005-elixir-twitch-ingress.md),
full design: [microservices/twitch-ingress](../../../web/docs/src/content/docs/microservices/twitch-ingress.md).

## What it does

- Forms a BEAM cluster via **libcluster** (Kubernetes DNS strategy when `BAGELBOT_K8S_HEADLESS_SERVICE` is set, EPMD
  strategy when `BAGELBOT_CLUSTER_HOSTS` is set, Gossip multicast auto-discovery otherwise). Shard ownership is distributed across nodes with **Horde**; when a node dies its shards
  re-home to survivors in seconds.
- A cluster-singleton `ConduitManager` reconciles the Conduit against Twitch (creates it, grows shard count, heals
  missing shard sessions) every 15s.
- One `ShardSession` GenServer per Conduit shard owns one WebSocket via the shared `Platform.WebSocket.Client` (no hidden lifecycle):
  - **Fresh connect:** waits for `session_welcome`, then binds the `session_id` to the shard via
    `PATCH /eventsub/conduits/shards`.
  - **No zombie connections:** a watchdog re-arms on every inbound frame; if Twitch's keepalive window (plus 5s
    grace) elapses silently, the socket is torn down and the shard reconnects with jittered exponential backoff
    (capped at 60s).
  - **`session_reconnect` is never skipped:** a second socket is opened to the provided `reconnect_url` while the
    old one keeps delivering; the old socket is closed only after the new one's `session_welcome`. If the handshake
    stalls past 30s, the shard falls back to a full fresh reconnect (which re-binds).

## Event routing

There are exactly three outbound lane subjects (`NATS_INGRESS_PREMIUM_SUBJECT`, `NATS_INGRESS_STANDARD_SUBJECT`, `NATS_SUBJECT_LANE_STREAM`). Every event published to a lane carries its EventSub
`type` in the payload; consumers filter on the payload, not the subject.

- `twitch.ingress.event.premium` / `twitch.ingress.event.standard`: all events, laned by broadcaster status.
- `twitch.ingress.event.stream`: **only** `stream.online` and `stream.offline`. Each of those events is published
  to the stream subject and also to the broadcaster's premium or standard subject. Banned broadcasters lose the
  second copy.

For `channel.chat.message` notifications there are exactly three outcomes (`Ingress.Pipeline`):

1. Chatter is one of the **special user IDs** (`TWITCH_SPECIAL_USER_IDS`, from the secret store): publish to the
   **premium** lane, always, even when the broadcaster is on the free tier.
2. Message text starts with `!` (leading whitespace is ignored): publish to the lane matching the **broadcaster's** status.
3. Plain chat: publish the first line immediately and fold identical lines into
   sender cohorts through the scheduler-sharded `Ingress.Squash.Pool`.

Broadcaster status is never read from MySQL directly (per the data-and-state ownership rules). It is fetched over
**NATS request-reply** from the owning Go service (`NATS_BROADCASTER_STATUS_SUBJECT`), through an in-process ETS
read-through cache (`Ingress.BroadcasterCache`, TTL `BROADCASTER_CACHE_TTL_SECONDS`). Cache entries are evicted by
invalidation messages on `<NATS_CACHE_INVALIDATION_PREFIX>.status` (`{"broadcaster_id": "<id>" | "*", "keys": [...]}`,
the shared bus feed, read through `Platform.Invalidations`). RPC failures degrade to the standard lane and are negative-cached for 5s.

Other EventSub types ride the same two lanes, routed by the event's broadcaster through the same cache. Events
without an extractable broadcaster (`broadcaster_user_id`, or `to_broadcaster_user_id` for inbound raids) default
to standard.

Two paths sit beside the lanes:

- **Chat copies.** While a Chatbox overlay is open for a channel, its chat is also copied, before squashing, to
  `chat.premium.<channel>` or `chat.standard.<channel>`. `channel.chat.message_delete`,
  `channel.chat.clear_user_messages` and `channel.chat.clear` go only to `chat.moderation.<channel>` and never enter
  a lane. The controls gateway selects the channels through its `chat.presence.*` lease. Trial channels are never copied.
- **Trial handoff.** When a subject is configured, admitted trial chat is copied to external moderation. The
  [AutoMod page](../../../web/docs/src/content/docs/microservices/automod.md) describes the contract.

## Configuration

| Variable                            | Purpose                                                        | Default                                       |
|-------------------------------------|----------------------------------------------------------------|-----------------------------------------------|
| `BAGELBOT_CLUSTER_HOSTS`            | Comma-separated peer long-names (EPMD strategy). Empty: Gossip. | (empty, Gossip auto-discovery)               |
| `TWITCH_CLIENT_ID` / `TWITCH_CLIENT_SECRET` | App credentials for Helix.                             | (required)                                    |
| `TWITCH_CONDUIT_ID`                 | Pinned Conduit to own; outgress enrolls into the same ID.      | (required)                                    |
| `TWITCH_CONDUIT_SHARD_COUNT`        | Shard floor; autoscale and manual targets never go below it.   | `2`                                           |
| `TWITCH_CONDUIT_MAX_SHARDS`         | Hard ceiling for manual and automatic shard counts.            | `11`                                          |
| `INGRESS_CAPACITY_POD_RATED_EPS`    | Measured cached-path capacity per live ingress pod.             | `140000`                                      |
| `INGRESS_CAPACITY_NATS_RATED_EPS`   | Live-cluster direct-hub PubAck capacity shared by the fleet.     | `123000`                                      |
| `INGRESS_CAPACITY_WEBSOCKET_RATED_EPS` | Rated read/decode capacity per conduit WebSocket.            | `16000`                                       |
| `INGRESS_CAPACITY_TARGET_UTILIZATION_PCT` | Autoscale and dashboard operating target.                  | `75`                                          |
| `INGRESS_PUBLISH_BATCH_SIZE`          | Scheduler-local JetStream publish cohort size.                 | `128`                                         |
| `INGRESS_PUBLISH_SEND_CONCURRENCY`    | Persistent NATS send lanes per publisher connection.           | `22`                                          |
| `INGRESS_PUBLISH_BATCH_WAIT_MS`       | Maximum wait for a partially full publish cohort.               | `1`                                           |
| `INGRESS_PUBLISH_WIRE`                | Cohort wire: `atomic` (one commit PubAck per cohort, ADR-050) or `single` (per-event PubAck). An ambiguous outcome drops the whole cohort on `atomic` (up to `INGRESS_PUBLISH_BATCH_SIZE` = 128 events) against exactly 1 on `single` (see the blast-radius note below). Anything else warns on stderr and stays `atomic`. | `atomic` |
| `INGRESS_PUBLISH_BATCH_INFLIGHT`      | Unresolved atomic batches per shard. Sized by the FLEET budget, not by local latency: the broker caps open batches at 50 per stream and 3 replicas × 2 schedulers × 8 = 48. Cohorts over budget publish individually. | `8` |
| `INGRESS_PUBLISH_BATCH_HOLD_MS`       | How long a swept atomic batch keeps its local in-flight slot. Nothing on the wire cancels an open batch, so this must match the broker's batch inactivity timeout. | `10000`                  |
| `TWITCH_EVENTSUB_WSS_URL`           | EventSub WebSocket endpoint.                                   | `wss://eventsub.wss.twitch.tv/ws?...`         |
| `TWITCH_SPECIAL_USER_IDS`           | Comma-separated chatter IDs that always go premium.            | (empty)                                       |
| `NATS_HOST` / `NATS_PORT`           | NATS connection.                                               | `127.0.0.1` / `4222`                          |
| `NATS_INGRESS_PREMIUM_SUBJECT`      | Premium lane subject (all event types).                        | `twitch.ingress.event.premium`                |
| `NATS_INGRESS_STANDARD_SUBJECT`     | Standard lane subject (all event types).                       | `twitch.ingress.event.standard`               |
| `NATS_SUBJECT_LANE_STREAM`          | Dedicated lane for stream.online / stream.offline only.        | `twitch.ingress.event.stream`                 |
| `NEW_RELIC_LICENSE_KEY`             | Enables the New Relic agent; absent: agent disabled, no-op.    | (empty)                                       |
| `NEW_RELIC_APP_NAME`                | New Relic application name.                                    | `itsbagelbot-twitch-ingress`                  |
| `NATS_BROADCASTER_STATUS_SUBJECT`   | Request-reply subject for broadcaster status.                  | `rpc.broadcaster.status.get`            |
| `BROADCASTER_STATUS_TIMEOUT_MS`     | RPC timeout.                                                   | `2000`                                        |
| `NATS_CACHE_INVALIDATION_PREFIX`    | Cache invalidation subject prefix, shared with the Go services. | `cache.invalidate`                      |
| `BROADCASTER_CACHE_TTL_SECONDS`     | Status cache TTL.                                              | `300`                                         |
| `INGRESS_SQUASH_PARTITIONS`         | Independent duplicate-cohort owners.                           | Online scheduler count                        |
| `INGRESS_DISPATCHER_MAX_RUNNING`    | Direct-dispatch worker ceiling; also part of admission capacity. | `512`                                         |
| `INGRESS_DISPATCHER_MIN_RUNNING`    | Workers kept when idle.                                         | `8`                                           |
| `INGRESS_DISPATCHER_SCALE_INTERVAL_MS` | How often the pool compares admitted work to its size.       | `100`                                         |
| `INGRESS_DISPATCHER_SHRINK_AFTER_MS` | Window whose peak sets the size the pool shrinks to.           | `30000`                                       |
| `INGRESS_DISPATCHER_RETIRE_GRACE_MS` | Wait before stopping a drained worker removed from dispatch.   | `1000`                                        |
| `INGRESS_DISPATCHER_MAX_QUEUE`      | Total bounded worker-mailbox allowance.                         | `20000`                                       |
| `INGRESS_DISPATCHER_MAX_PER_BROADCASTER` | Per-broadcaster cap on in-flight dispatcher work.               | `2048`                                        |
| `INGRESS_PUBLISH_ACK_TIMEOUT_MS`    | PubAck wait before an outcome counts as ambiguous.              | `2000`                                        |
| `INGRESS_PUBLISH_ATTEMPTS`          | Publish attempts per event after a definite negative PubAck.    | `3`                                           |
| `INGRESS_DISPATCHER_COMPLETION_BATCH_SIZE` | Worker-local completion batch bound.                     | `4`                                           |
| `INGRESS_DISPATCHER_COMPLETION_FLUSH_MS` | Maximum wait for a partial completion batch.                | `25`                                          |
| `INGRESS_PUBLISH_CONNECTIONS`       | Independent NATS writers and PubAck collectors.                 | Online scheduler count                        |
| `INGRESS_PUBLISH_MAX_PENDING`       | In-flight PubAck window per NATS writer.                        | `16384`                                       |
| `LOG_LEVEL`                         | Logger level.                                                  | (inherited)                                   |

### Atomic-wire blast radius

Both wires are structurally dedup-free (no `Nats-Msg-Id` is ever attached), so
both follow the same rule: an *ambiguous* outcome (ack timeout, malformed
PubAck, a send error after part of the write is on the socket) drops rather
than replays, because a replay could double-store. Only a *definite* negative
PubAck, which proves the broker stored nothing, is re-driven.

What differs is how much one ambiguous outcome costs. `single` resolves one
event per PubAck, so it drops 1. `atomic` resolves the whole cohort with one
commit PubAck, so it drops up to `INGRESS_PUBLISH_BATCH_SIZE` = 128.

Nothing is lost silently: every dropped event is counted in
`Nats/PublishFailed`. The operator signal is that counter's **shape**, not its
existence: on `atomic` it moves in cohort-sized steps, on `single` one event
at a time. `Nats/PublishFailed` climbing in steps is the cue to set
`INGRESS_PUBLISH_WIRE=single` (a value edit in `deploy/k8s/twitch-ingress.yaml`,
no rebuild), which buys per-event granularity back at one RAFT quorum round trip
per event.

Two neighbouring counters mean different things and should not be alarmed
together: `Nats/PublishBatchBypassed` is the local in-flight window filling (a
commit-latency signal), while `Nats/PublishBatchFallback` is the broker
refusing or rejecting a batch and the cohort re-driving per message. If it
climbs with 10210/429s, the fleet has crossed the broker's 50-per-stream cap and
the replica or scheduler count no longer matches the arithmetic above.
`Nats/PublishBatchHeadersIgnored` is neither failure nor fallback: the broker
stored the cohort as ordinary publishes because it never read the
`Nats-Batch-*` headers, which only a pre-2.14 server does.

## Monitoring

New Relic through `pkg/elixir/new_relic`, which isolates the official agent. With `NEW_RELIC_LICENSE_KEY` unset the agent is disabled and every
instrumentation call is a no-op (dev and test run unchanged). Counters land under `Custom/Ingress/*`:
`Published/<lane>`, `Dropped`, `Shard/Reconnects`, `Shard/ZombieTimeouts`, `Shard/SessionReconnects`,
`Cache/Loads`, `Cache/LoadErrors`, `Nats/PublishDropped`. Every drop total also emits a `<total>/<reason>`
sibling for declared bounded reasons (`Dispatcher/Dropped/capacity`,
`Nats/PublishDropped/overloaded`). Shard lifecycle is queryable as the
`IngressEvent` custom event type (`ShardUp` / `ShardDown`); attributes follow the
service-owned numeric/enum policy. BEAM VM metrics (run queues, memory, GC) are
collected automatically by the agent. Ingress retains its existing external
log-forwarder mode and licensed logger formatting; direct SDK log export and
automatic request/query/argument capture are disabled.

## Running

```sh
mix deps.get
mix test
iex --sname ingress-a -S mix   # start a node; start a second one and Gossip will cluster them
```

To exercise the keepalive/reconnect flows locally, run the Twitch CLI mock EventSub server
(`twitch event websocket start-server`) and point `TWITCH_EVENTSUB_WSS_URL` at it.

Benchmarks are not kept in this repository. Load generators and capacity probes
belong in an operator's working copy for the duration of a measurement: when
they live in the tree they get built and published as container images on
unrelated commits, and they accumulate the broker grants and Falco exceptions
they need until those become permanent. If a hot-path change needs numbers,
write the harness locally and match the production VM's scheduler configuration
so the result transfers:

```sh
export ERL_FLAGS='+S 2:2 +SDcpu 2:2 +SDio 2 +sbwt short +sbwtdcpu none +sbwtdio none'
```

The capacity figures those measurements produced are not lost with the
harnesses: the per-pod event rating and the shard ceiling live as documented
constants in `config/runtime.exs`, and `test/capacity_test.exs` holds them.

The release reaches JSON only through `Platform.Sift` (Torque, sonic-rs) for
Twitch frame decoding, NATS event encoding and the control-plane RPCs.
`DateTime` values encode as ISO 8601 strings.

Production runs as a Mix release (`MIX_ENV=prod mix release`), one BEAM node per container, distribution bound to
the tailnet only.

## Shared infrastructure

NATS connections, consumers and the timed publisher transport use `Platform.Nats`;
Twitch sockets use `Platform.WebSocket.Client`. Ingress retains its own routing,
PubAck tracking, cohort batching and reconnect policy. The publisher keeps its
single JSON-to-binary flattening step and passes that binary through the shared
wire without an extra payload copy. Trial state and telemetry use the shared
Valkey and New Relic packages. The shared Cowboy package serves the status listener
with two acceptors and the existing optional paired TLS configuration.
