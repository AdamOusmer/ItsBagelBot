---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Twitch ingress
description: "Receives Twitch EventSub notifications through a Conduit and supervised WebSocket shard sessions."
docType: reference
---

## Responsibilities

Ingress normalizes and routes events to lanes for Sesame and other consumers. It folds repeated plain chat while retaining sender information; commands bypass that squash. Stream lifecycle events also go to a dedicated stream lane. Sesame owns behavior and Outgress owns general Twitch effects and enrollment.

## Interfaces

The legacy event subjects are `twitch.ingress.event.{premium,standard,stream}`. Status lookup defaults to `rpc.broadcaster.status.get`; status invalidations use `cache.invalidate.status`.

Shard sessions hand notifications to a bounded dispatcher. The pipeline checks the event, chooses a lane and publishes the shared envelope. A publish admission is not the same as a JetStream acknowledgement. Stream online/offline events are published both to the stream lane and the ordinary lane, subject to channel eligibility. Status comes from RPC rather than another service’s database.

When a Chatbox overlay is open for a channel, Ingress copies that channel’s chat to `chat.premium.<channel>` or `chat.standard.<channel>` before squashing. The [controls gateway](/microservices/controls-gateway/) renews a presence lease that lists the watched channels. Message deletions, user clears and chat clears go only to `chat.moderation.<channel>`; they never enter the bot lanes. Trial channels are never copied. A separate, optional handoff sends trial chat to [external moderation](/microservices/automod/).

```mermaid
flowchart LR
  Twitch --> Shard --> Dispatcher --> Pipeline
  Pipeline --> Squash --> Lane[Event lane]
  Pipeline --> Stream[Stream lane]
  Pipeline --> Chat[Chat copies]
```

## State and dependencies

Ingress owns Conduit management and shard sessions. It obtains channel status through RPC.

## Failure behavior

Local admission to the publisher is distinct from a JetStream storage acknowledgement. Chat copies are best effort: stale copies are dropped, copying stops when the presence lease expires, and neither case delays the bot lanes.

Each publisher connection uses a reconnect interval chosen between 251 and 500 ms. While detached, the publisher checks every 100 ms for a connection to attach its acknowledgement subscription. A single publish can retry an explicit rejection within its attempt budget. A missing or ambiguous acknowledgement ends the attempt without replay because the broker may already have accepted the event.

## Code map

Source: [app/twitch/ingress/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/twitch/ingress). See `lib/ingress/application.ex`, `pipeline.ex`, `shard_session.ex`, `squash.ex`, `chat_fork.ex`, `chat_presence.ex`, and `nats/`; the shared envelope is `internal/domain/event/lane/lane.go`.

## Validation

From `app/twitch/ingress/`, run `mix test`. Inspect `lib/ingress/nats/publisher/` for broker verdicts and `test/` for focused cases.
