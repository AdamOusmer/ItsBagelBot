<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved.
     Proprietary. No license granted. See LICENSE.md. -->
# Controls Gateway

The Elixir/Cowboy gateway serves the OBS browser sources on
`https://overlay.itsbagelbot.com`. The TTS beta at `/tts#<token>` exchanges the
fragment token for a signed session, delivers clip notifications over SSE and
streams audio from JetStream Object Store. Visual overlays at `/o#<token>` (and the
`/powered#<token>` alias) send the token as a bearer credential on each request,
fetch the overlay document from Projector and follow it over SSE. The Overlays
service owns token issuance and revocation for both. Chatbox overlays also receive
live chat copied by Twitch Ingress.

The gateway mounts:

- `/tts`, `/tts/session`, `/tts/events`, `/tts/ack`, `/tts/progress` and `/tts/clip/<event_id>`
- `/o`, `/o/doc`, `/o/events`, `/o/ack`, `/o/progress` and `/o/shown`
- `/powered` and `/powered/<path>`
- `/healthz` and `/readyz`

The desktop WebSocket handler is unmounted.

See [context.md](context.md) for the protocol, JetStream resources and deployment
dependencies.

## Running

```sh
mix deps.get
mix test
MIX_ENV=prod mix release
```

Integration tests need `nats-server` on `PATH`. The TTS tests create their own
file-backed stream and Object Store bucket in a local JetStream server.
