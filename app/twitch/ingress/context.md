# Twitch ingress context

Agent guide for the Elixir EventSub receiver. For unfamiliar terms see [shared language](../../../CONTEXT.md). For ownership see [app map](../../../CONTEXT-MAP.md).
This describes the current merged Elixir routing and trial observation code.

## Purpose and boundary

Ingress owns the Twitch EventSub Conduit and its WebSocket shard sessions.
It receives, normalizes, routes and publishes events; it does not run commands
or impose moderation consequences. Sesame owns command behavior; Twitch outgress
owns authenticated Twitch execution and EventSub subscription enrollment.
Ingress may call Helix to manage its Conduit and bind shard sessions.
It obtains broadcaster status through RPC, never by reading MySQL.

## Local nomenclature

- **Conduit:** Twitch's delivery resource distributing subscriptions over shards.
- **Shard:** one Conduit slot; not a Kubernetes pod or a duplicate-chat owner.
- **Shard session:** supervised owner of the socket currently bound to a shard.
- **Singleton:** cluster-wide manager/scaler ownership registered through Horde.
- **Lane:** premium, standard or stream transport priority, carried in payloads.
- **Special user:** configured chatter ID whose chat always gets premium priority;
  this does not grant the broadcaster Premium access.
- **Squash/cohort:** identical plain-chat text folded with individual senders.
- **Trial:** observed unregistered channel; trusted receiver metadata marks its
  events so downstream services cannot act for it. See the root glossary.
- **PubAck:** JetStream storage verdict, distinct from local publish admission.

## Start with these files

| Change | Read first |
| --- | --- |
| Boot/cluster/service ownership | [application.ex](lib/ingress/application.ex), [bootstrapper.ex](lib/ingress/bootstrapper.ex), [singleton.ex](lib/ingress/singleton.ex) |
| Socket watchdog, reconnect, handoff | [shard_session.ex](lib/ingress/shard_session.ex), [shared WebSocket client](../../../pkg/elixir/websocket/lib/platform/web_socket/client.ex), [drain.ex](lib/ingress/drain.ex) |
| Conduit reconciliation and placement | [conduit_manager.ex](lib/ingress/conduit_manager.ex), [shard_distribution.ex](lib/ingress/shard_distribution.ex), [rebalance.ex](policy/lib/rebalance.ex) |
| Event shape and priority | [pipeline.ex](lib/ingress/pipeline.ex): `handle_event/2`, `route/2`, `decide/3`, `emote_spans/1` |
| Duplicate chat handling | [squash.ex](lib/ingress/squash.ex), [squash/pool.ex](lib/ingress/squash/pool.ex), [window.ex](policy/lib/window.ex) |
| Bounded delivery and broker verdicts | [dispatcher.ex](lib/ingress/dispatcher.ex), [scaler.ex](lib/ingress/dispatcher/scaler.ex), [nats.ex](lib/ingress/nats.ex), [publisher.ex](lib/ingress/nats/publisher.ex), [wire.ex](lib/ingress/nats/publisher/wire.ex) |
| Status lookup/invalidation | [broadcaster_cache.ex](lib/ingress/broadcaster_cache.ex) |
| Trials and registration eviction | [trial_receiver.ex](lib/ingress/trial_receiver.ex), [trials.ex](lib/ingress/trials.ex), [trial_user_changed.ex](lib/ingress/trial_user_changed.ex) |
| Trial handoff to external moderation | [trial_admission.ex](lib/ingress/trial_admission.ex), [automod_trial_lane.ex](lib/ingress/automod_trial_lane.ex) |
| Chat copies for the Chatbox overlay | [chat_fork.ex](lib/ingress/chat_fork.ex), [chat_fork/publisher.ex](lib/ingress/chat_fork/publisher.ex), [chat_presence.ex](lib/ingress/chat_presence.ex) |
| Capacity and scaling | [capacity.ex](lib/ingress/capacity.ex), [shard_scaler.ex](lib/ingress/shard_scaler.ex), [shard_scaler_policy.ex](policy/lib/shard_scaler_policy.ex) |
| Effective configuration | [runtime.exs](config/runtime.exs), [config.ex](lib/ingress/config.ex), `lib/ingress/config/` |
| HTTP/RPC health and telemetry | [status_plug.ex](lib/ingress/status_plug.ex), [health.ex](lib/ingress/health.ex), [metrics.ex](lib/ingress/metrics.ex), [trace.ex](lib/ingress/trace.ex) |

## Shared transport boundaries

Ingress uses `Platform.Nats` for connection and consumer builders, requests and
subscriptions. `Platform.Nats.Settings` builds connection settings with per-host
TLS identity. Ingress uses `Platform.Valkey` for trial storage and
`Platform.WebSocket.Client` for Twitch sockets. Service code retains EventSub
session policy, NATS subject routing, and PubAck/atomic-batch handling. The shared NATS wire preserves the
bounded publish timeout, headers and existing binary/iodata path; keep the
single JSON flattening step in `publish_acked` and avoid copying or collecting
per event. `Platform.NewRelic` owns telemetry integration and `Platform.Startup` owns
shared startup facilities. The shared Cowboy package serves the ingress HTTP status listener with
two acceptors and the existing paired TLS certificate/key configuration.

## Routing and shared contracts

1. Shard sessions decode notifications and hand bounded work to the dispatcher.
2. `Pipeline.route/2` checks chat size, extracts broadcaster and chooses a lane.
3. Special chatter IDs precede command detection. Commands tolerate leading
   whitespace and bypass squash; repeated commands remain separate invocations.
4. Plain chat publishes its first occurrence immediately; subsequent equal lines
   are folded with sender identity/timing. Do not discard those sender records.
5. Stream online/offline events are dual-published to the dedicated stream lane
   and the broadcaster's ordinary lane. Banned channels lose the ordinary copy.
6. Unknown broadcaster extraction falls back to standard. Cache lookup failures
   degrade to standard and have a short negative-cache window.

Legacy subjects are `twitch.ingress.event.{premium,standard,stream}`.
Chat has a flattened envelope; non-chat events retain nested `event` data.
Preserve `type`, `lane`, `msg_id`, event identity, receive time and shard metadata.
`chat_message_id` identifies the actual Twitch chat line, while notification IDs
identify transport events. Emote offsets count Unicode codepoints, end-exclusive.
Trial provenance is derived from receiver metadata only; trial reception and
Conduit membership have their own lifecycle and generation handling.

When `automod_trial_subject` is configured, `TrialAdmission` hands admitted trial
chat to `AutomodTrialLane` before squashing. `Pipeline.trial_chat_input/3` builds
one `chat_input` event per valid message, partitioned by channel. Overload and
publication failures count `Trial/AutomodLaneDropped`; no decision comes back.

The chat fork feeds the Chatbox and pet overlays. A cheer adds `bits` to its chat
fact; other messages leave the key out. The controls gateway publishes a
`chat.presence.<boot id>` lease listing watched channels, and `ChatPresence`
expires a lease after 45 seconds without renewal. For watched channels,
`ChatFork` copies chat before squash to `chat.premium.<channel>` or
`chat.standard.<channel>`. Message deletions, user clears and chat clears go only
to `chat.moderation.<channel>`, never to the bot lanes. Trial channels are never
copied. Copies use core NATS, have no replay and are dropped once stale
(`ChatFork/Stale`), so they cannot hold back the lanes.

Ingress configures its RPC leaf and BUS hub separately because they use different
identities. The shared `Platform.Nats.LeafFailback` targets the `:gnat` RPC connection, and
`Platform.Nats.HubFailback` targets the hub connection plus the PubAck publisher
shards listed by `Ingress.Nats.PublisherPool.hub_failback_connections/0`.
This topology uses the lower-level `Platform.Nats` connection and wire APIs.
Status lookup defaults to `rpc.broadcaster.status.get`; invalidations to
`cache.invalidate.status`. Admin/scale/trial/Conduit responders are wired
in `application.ex`; consult `rpc.ex` before changing subject aliases.

## Invariants and pitfalls

- Trial promotion is event-driven: `data.users.changed` stops the trial row on every pod;
  the receiver checks registration only at lease acquisition, never per tick.
- Horde shard redistribution is passive; deterministic placement and graceful
  make-before-break drain handle scaling/rollouts. Do not add a competing mover.
- Session reconnect opens the replacement before closing the delivering socket;
  keepalive timeout and failed reconnect must still lead to a fresh rebind.
- Queues, dispatch mailboxes and in-flight publishes are explicitly bounded.
- Fleet publication carries no broker dedup ID. Ambiguous PubAck/send outcomes
  drop rather than replay; only definite broker negatives justify re-driving.
- Atomic publish wire resolves a whole cohort; one ambiguous verdict can lose up
  to the batch bound. Single wire reduces that blast radius to one event.
- Root vocabulary distinguishes Twitch VIP badges from ItsBagelBot VIP accounts.

## Local verification

Run from `app/twitch/ingress` with the Elixir/OTP versions in [Containerfile](Containerfile).
The application disables service startup in tests; inspect [test_helper.exs](test/test_helper.exs).

```sh
mix deps.get
mix test
mix test test/ingress_test.exs test/shard_session_test.exs
mix test test/nats_publisher_atomic_test.exs test/nats_publisher_wire_test.exs
```

For connected local runs, use the configuration contract in [README.md](README.md):
`iex --sname ingress-a -S mix` starts a live node and needs service credentials.
Do not run a second owner against production merely to exercise a change.
