---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Controls gateway
description: "Serves the TTS and visual overlay browser sources for OBS."
docType: reference
---

## Responsibilities

The gateway serves OBS browser sources on `https://overlay.itsbagelbot.com`:
speech at `/tts#<token>` and visual overlays, including song requests and the
Chatbox, at `/o#<token>`. It pushes updates to open pages and carries out no bot
behavior. The [Overlays service](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/db/overlays)
issues, rotates and revokes tokens.

## Interfaces

The speech page exchanges its fragment for a signed cookie at
`POST /tts/session`. `GET /tts/events` delivers clip events and
`GET /tts/clip/<event_id>` streams WAV audio scoped to the session's user.
Visual overlays send their token as a bearer credential on each request:
`/o/doc` returns the overlay document and `/o/events` opens its update stream.
Pages report back through `ack`, `progress` and `shown` routes. `/powered`
serves the Powered by Bagel page and its assets.

Chatbox sources also receive live chat. The gateway subscribes to the
`chat.*` subjects of a channel while a Chatbox is open for it, and renews a
lease on `chat.presence.*` so that Twitch Ingress knows which channels to copy.

The gateway serves `/healthz` and `/readyz`. The desktop WebSocket is unmounted.

## State and dependencies

JetStream keeps clip and alert events, and clip audio, for five minutes. A
delivery stays pending until its page acknowledges it. Delivery is at least
once, so pages discard event IDs they have already handled. Chat is live only:
messages sent while a source is disconnected are not replayed.

## Failure behavior

Revocation closes the event stream. Missing or expired audio returns 404. A
closed stream returns its unacknowledged events for another delivery.
`/readyz` fails while the gateway drains or while a required NATS connection,
subscription or consumer is unavailable.

## Code and validation

See [app/controls/gateway](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/controls/gateway).
Run `mix deps.get` and `mix test` from that directory with `nats-server` on
your PATH.
