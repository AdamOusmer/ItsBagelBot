# Gossip context

Gossip is the Go gateway for external APIs. Callers request typed data or external actions over NATS RPC; Gossip owns fetching, normalization, caching, credential resolution, and upstream budgets. It has no MySQL schema and consumes no JetStream event lanes.

For unfamiliar terms see [shared vocabulary](../../CONTEXT.md). For ownership see [context map](../../CONTEXT-MAP.md). This guide describes the current source; provider availability depends on runtime configuration.

## Language

| Term | Meaning here |
| --- | --- |
| Provider | One external system, exposing a named set of RPC endpoints. This is Gossip's equivalent of a Sesame module, not a bot command. |
| Endpoint | One provider verb, addressed as `<prefix>.<provider>.<endpoint>`. The default prefix is loaded in config. |
| Flow | The declared identity → cache → admission → fetch → reply path for an endpoint. Bespoke handlers can implement different orchestration. |
| Identity | Validated request identity with separate upstream ID and cache key; account, channel, and static identities have different semantics. |
| Trusted lane | Direct HTTP egress for explicitly trusted, configuration-owned upstreams. |
| WARP lane | HTTP egress through the local WARP SOCKS proxy for untrusted destinations. This is an HTTP route, distinct from Twitch event lanes. |
| Fetch definition | A broadcaster-authored URL, extraction path, active flag, and optional key label, owned by Commands. |
| Key label | A reference to a broadcaster's stored secret, not the secret itself. |
| Dry run | A custom fetch rehearsal that can include a bounded response sample for the dashboard's field picker. |

## Code navigation

| Location | What it does |
| --- | --- |
| [main.go](main.go) | Builds infrastructure and dependencies, registers providers, wires credential/projection clients, and serves health. |
| [internal/config/config.go](internal/config/config.go) | Subject prefixes, provider credentials, enable flags, upstream URLs, cache/rate settings. |
| [internal/providers/all.go](internal/providers/all.go) | Authoritative provider registration and enable/credential gates. Start here to explain an unanswered provider subject. |
| [internal/provider/provider.go](internal/provider/provider.go) | Provider/endpoint contracts and dependency interfaces. |
| [internal/provider/builder.go](internal/provider/builder.go) | Fluent authoring API and HTTP trust declaration. |
| [internal/provider/flow.go](internal/provider/flow.go) | Cached endpoint skeleton, identity validation, reply shaping, and admission timing. |
| [internal/engine/engine.go](internal/engine/engine.go) | NATS endpoint pools, timeouts, decoding, instrumentation, and response encoding. |
| [internal/core/cache.go](internal/core/cache.go), [bytes.go](internal/core/bytes.go) | Typed and pre-marshaled caches, request collapse, freshness, negative entries, and background revalidation. |
| [internal/core/http.go](internal/core/http.go) | Shared HTTP transports, guarded destination resolution, redirect/body limits, and WARP routing. |
| [internal/core/](internal/core/) | Credential RPC clients, error/reply helpers, and limiter helpers shared by providers. |
| [shared Gossip contracts](../../internal/domain/rpc/gossip/gossip.go) | Request, reply, and subject naming shared with callers. |

Provider packages under [internal/providers/](internal/providers/) cover Urchin, Hypixel/Mojang, MCSR Ranked, Paceman, Fortnite, CODM, Govee, Clash Royale, Valorant, Spotify, Gemini text-to-speech (`tts`), and custom URL fetches. Open the named package for endpoint declarations and reply parsing; registration is centralized in `all.go`.

The `tts` provider selects Vertex AI when `GOOGLE_VERTEX_CREDENTIALS` contains a service-account JSON key. `GOOGLE_VERTEX_PROJECT` defaults to the key's project ID and `GOOGLE_VERTEX_LOCATION` defaults to `global`. Without Vertex credentials, a non-production `APP_ENV` uses Gemini Interactions with `GEMINI_API_KEY`. Production (the default when `APP_ENV` is unset) never builds the Gemini backend, so the provider disables itself and Gossip still starts. Every Vertex request sends explicit safety settings. Vertex sends style as `speechMetadata.style` on the text part and may return either WAV or raw L16 PCM. Both backends use `GEMINI_TTS_TEMPERATURE`, which defaults to `1.5` and accepts values from `0` through `2`. An invalid value fails Gossip startup.

The Kubernetes workload selects the Flash-Lite speech model. Voice names and the
text limit come from `internal/domain/voiceplan`. Synthesis shapes text before applying the 500-rune limit and counting billable characters. It normalizes whitespace and long punctuation runs, reads unknown angle-bracket tags as plain text, and requires a letter or digit outside recognized tags. It keeps up to four expressive tags, including up to three pauses and at most one long pause. It drops consecutive duplicate tags separated only by whitespace or punctuation and removes pauses outside the first and last spoken text.

## Request and ownership flow

1. Sesame or a web server calls a Gossip subject. `engine.Serve` registers each endpoint in queue group `gossip-rpc`, with a separate bounded pool per subject.
2. A flow validates the identity and checks the shared Valkey cache. Cache hits can return pre-marshaled bytes directly; upstream admission is spent on actual fetches.
3. The provider calls its external API through the builder-selected transport and normalizes the result into the shared reply contract.
4. Modules supplies per-broadcaster Govee/Spotify credentials by internal RPC. A newly typed Spotify app or Govee key comes with the dashboard's request instead, so it is checked before Modules stores it; never log or cache it. Commands supplies fetch keys; projected Commands definitions supply custom fetch metadata. Gossip does not own their authoring or persistence.
5. Errors use the reply's conventional `error` field. A missing provider registration leaves its subjects unanswered; do not interpret that as an empty success response.

## Overlay delivery

[Overlay pages](overlay_pages.go) validate gateway presence, reconnect to the
jobs bus and publish typed frames. [Spotify](song_pages.go) and
[MCSR](ranked.go) use separate queue groups so a Spotify worker cannot consume a
ranked notice on behalf of an MCSR worker. Each watch owns its cache and refresh
schedule. The gateway filters frames by template before forwarding them over SSE.

## Ranked overlays

[Gateway presence](overlay_pages.go) registers the first open page in Valkey and schedules
an initial observation. Before stream start the [worker](internal/providers/mcsr/watch.go)
uses the projected MCSR module account to show current Elo. The last close or loss
of all page heartbeats for 90 seconds ends this preview.

Sesame supplies the linked account and Twitch stream lifecycle through the existing
MCSR session endpoints. Stream start promotes an existing preview to a live watch.
A page opened during a stream can also start a watch. Once live, it survives every
page closing until stream end clears the schedule. Late heartbeats cannot start a
new preview. Valkey coordinates observations across Gossip replicas and stores
frames for SSE replay. Only Gossip contacts the upstream API.

While any overlay is watched, one replica reads the [global match feed](internal/providers/mcsr/feed.go)
every five seconds, the upstream cache lifetime. One request covers every channel, so traffic does not grow with
overlays. Each read asks for a slightly different number of matches, so a request stuck upstream does not hold up the next one.
The position lasts one minute. A feed that cannot read for longer, or that finds more new matches than one page holds,
starts over from the newest match instead of paging through the backlog.
The feed carries all match types. Gossip folds new matches, oldest first,
into the stored [player](internal/providers/mcsr/player.go) and sends a frame to
each channel following that player.

A player's profile loads once, when tracking starts. A session already in progress
also loads up to 12 ranked games. The profile loads again when the pre-match Elo
does not match, on placements and decay, or after the feed starts over.
If the feed is unavailable, each channel falls back to a profile check every minute.
The provider allows 3000 requests per ten minutes with `MCSR_API_KEY` and 500
without it. `MCSR_RATE_LIMIT` overrides both. The feed owns 150 of those, so chat and
overlay loads cannot stall it. A quarter of the rest is reserved for premium channels.
Overlay profile loads get a third of the rest, with the same premium reserve. Opened
premium overlays also load ahead of waiting free ones.

The profile, session and last match endpoints answer from the tracked player while
the feed is current. Head-to-head answers stay cached until the player's next match.
Upstream ranks settle about a minute after a match, so each feed read overlaps the
last 60 matches to pick up the new rank. After 30 minutes without a match, the
profile endpoint loads the profile again on request.
Consumers receive a compact frame on `overlays.state.<user_id>` and the gateway
forwards it only to authorized MCSR sources.

## Editing rules and pitfalls

- Add a provider package plus registration in `providers.All`; keep `main.go` focused on infrastructure. Add shared contracts and caller wiring when introducing new verbs.
- Declare `.Trusted()` before constructing clients. Without it, the builder selects WARP. Custom user URLs must keep the guarded WARP route; a dead sidecar fails closed rather than falling back to direct egress.
- Endpoints run concurrently with themselves. Guard captured mutable state and retain per-subject budgets so slow endpoints cannot block unrelated cache hits.
- A game session (MCSR, Fortnite) covers the running stream only. Twitch can deliver the previous stream's end one to two minutes after the next start, so `session_end` leaves a baseline less than three minutes old in place (`SessionJustStarted` in [core](internal/core/session.go)). An MCSR baseline first made by a `session` read still ends. Sesame sends the stream's start time with `session`; a baseline older than that is replaced, and a live ranked overlay goes on from the new one. Without a start time the stored baseline is kept.
- Set caller timeouts for `tts.synthesize` above its 25 s endpoint timeout.
- Speech jobs: Gossip pulls `GOSSIP_JOBS` (durable `gossip-jobs`, one goroutine per message, no worker pool), synthesizes in-process through `tts.Synthesizer`, stores the clip, records usage and publishes the overlay event (`internal/voice`). Sesame runs the checks and resolves text, voice and style before publishing. Job synthesis allows 150 s; the RPC endpoint keeps 25 s.
- Speech safety: `synthesize` runs `moderation.CheckSpeechFloor` after shaping and refuses a hit locally. Each Google outcome becomes a `RefusalClass` on the reply. The reply `Reason` stays `refused` for every class except `empty`, which retries once after 2 s and then drops. The voice worker holds a job until `NotBefore`, drops it when the channel gate is paused, and records breaker refusals through `SpeechSafety` in `pkg/valkey`. Gossip never blocks viewers; manual blocks are enforced in Sesame. Google safety thresholds are `BLOCK_ONLY_HIGH` for hate and sexual content and `OFF` for harassment and dangerous content, on both Vertex and Gemini. Limits come from the config loader. Logs and telemetry carry classes and reasons only, never text or names.
- Credentials `GOSSIP_JOBS_BUS_JWT` and `GOSSIP_JOBS_BUS_NKEY_SEED` (role `gossip_jobs_bus`, account `CONTROLS_GATEWAY_RPC`) bind the `GOSSIP_JOBS` queue, the overlay streams and clip bucket. Gossip never creates them. Usage is recorded over the RPC connection via `rpc.internal.users.voice.record`.
- Cache absence separately from infrastructure failure. Preserve deadline-based freshness for answers that expire at a real boundary such as a daily shop reset.
- Build name keys with `core.CacheID`. It trims and folds only the letters A to Z, so an accented or look-alike spelling keeps its own answer. It joins parts with a colon, so escape free text that sits before an optional part.
- Never put decrypted fetch keys in projections, caches, or logs. Custom fetches revalidate destinations, bound extraction, and use channel/definition/host budgets. Only attempts that never get a connection to a host (name lookup, dial, TLS) count toward pausing it for every channel. Once it is connected, nothing later in the attempt counts, such as a slow or missing answer, a cut body, an unreadable redirect or a failure on another host. A refusal by policy, an unusable key, a stopped WARP sidecar and an attempt cut short by the caller's own deadline never count. The pause and the host budget treat two spellings as one host only when they differ in nothing but ASCII letter case.
- Spotify credentials belong to each broadcaster's registered application and grant; do not introduce a fleet-wide Spotify application assumption.
- Every Spotify Web API call goes through the provider's `do`, which spends the broadcaster's bucket and honors their hold. Spotify counts its quota per account, and a 429 holds every Spotify endpoint for that broadcaster for the full `Retry-After` (lockouts run past 15 hours). Repeated 403 answers hold the broadcaster too; a new connection clears that hold and the counted refusals, never the 429 hold. Pinned replies still stop at five minutes and then meet the hold again. `playerqueue` with `track_id` set to the last seen track reads only now playing and answers `unchanged` while that track plays. While a sent song request is still up next, its ten-second checks read only the queue; player progress is read again when the song ends or the request leaves the queue.
- WARP health checks listener reachability, not successful external traffic. Its failure degrades this service because direct providers can still answer.

## Focused validation

Run from the repository root:

```sh
go test ./app/gossip/...
go test ./app/gossip/internal/provider ./app/gossip/internal/core
go test ./app/gossip/internal/providers/custom
```

For changes shared with bot variables, also test the relevant Sesame module/engine packages. For WARP routing changes, inspect [the sidecar guide](../warp/context.md) and [deployment](../../deploy/k8s/gossip.yaml).

## Song requests

Gossip owns Spotify queue observation and writes. The request handler in
[songs.go](songs.go) serves Sesame commands. Dashboard removals use the separate
`spotify.unqueue` subject. It accepts a channel and a selection of request
IDs. If any selected item has moved into playback or delivery, the entire
selection stays unchanged. The dashboard cannot invoke Sesame’s command
subject. Sesame sends Gossip the module, chat and live decisions. The
module configuration stays in Sesame.

Concurrent admissions and dashboard reads share one playback observation
per channel per instance. Each caller receives its own copy. Gossip checks
each viewer’s quota when committing their request. Both clients use the guarded
`spotify.next` endpoint. Only the observer can submit a track. It holds
the first request for up to ten seconds, shortens that wait near the end of
a track and expedites a chat or dashboard skip. A desktop skip is detected
by the next playback observation. An uncertain submission stays blocked until
verified, dismissed or expired.

[Song pages](song_pages.go) receive overlay presence and publish frames.
The [watch](../../pkg/songqueue/songwatch/watch.go) combines page leases and
request work per channel. Valkey notifications wake the scheduler. A shared
due index recovers missed notifications. The last page closing leaves active
requests scheduled. Pending redemption decisions remain until Sesame confirms
publication to Twitch outgress.
