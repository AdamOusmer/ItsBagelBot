# Sesame context

Agent guide for Twitch command/event behavior. For unfamiliar terms see [shared language](../../../CONTEXT.md). For ownership see [app map](../../../CONTEXT-MAP.md).

## Purpose and boundary

Sesame is the Go Twitch engine between ingress and outgress. It resolves channel
settings and custom commands, gates invocations, expands reply variables, runs
registered handlers and publishes typed Twitch requests. It does not hold Twitch
HTTP execution ownership or write authoritative module/command/user SQL rows.
Persistent owners are accessed through RPC; Projector/Valkey provide fast views.
Sesame does not score incoming chat or punish viewers automatically. The outgoing
floor check and speech screening are here, built on
[internal/moderation](../../../internal/moderation); there is no separate Outgress
reply-safety layer.

## Local nomenclature

- **Module:** immutable code registration plus an optional named channel setting.
  A module's code being registered does not mean a channel enabled its setting.
- **Registry:** indexed commands/events assembled once from `modules.All`.
- **Command:** parsed `!trigger`; built-in handlers and projected custom replies
  share permission/live/cooldown gates, but have different lookup sources.
- **Regress:** ingress priority carried through execution to the outgoing lane.
- **Context:** per-invocation module state, with envelope/settings/variable scopes.
- **Output/Emit:** handler's described consequence; pipeline serializes it for
  outgress. It is not a direct Twitch API call.
- **Variable/token/form/surface/scope:** use the root reply-template glossary;
  scope is an internal resolver grouping, not broadcaster-facing terminology.
- **Projection:** derived channel state read cheaply; its owner persists truth.
- **Trial:** observed channel that exercises processing with output suppressed.
- **Sequencer:** bounded per-broadcaster FIFO for stream lifecycle followups on
  one replica (timer/loyalty arm-disarm, greet resets and the play queue's stream
  start, which clears game counts, breaks and the last group's seats, keeps the
  waiting line and runs also while that module is off); cross-replica ordering uses
  versioned live writes. Queue overflow runs inline and loses FIFO ordering.

## Code navigation

| Change | Read first |
| --- | --- |
| Service wiring | [main.go](main.go), [wiring.go](wiring.go), [engine/deps.go](engine/deps.go), [internal/config/config.go](internal/config/config.go) |
| Full event flow | [engine/pipeline.go](engine/pipeline.go): `Process`, `runStages`, `newEmit`, `publishOutput`; [engine/trial.go](engine/trial.go): `processTrial` |
| Command precedence and gates | [engine/dispatch.go](engine/dispatch.go), [engine/parse.go](engine/parse.go), [engine/registry.go](engine/registry.go), [engine/module_gate.go](engine/module_gate.go) |
| Add/change a module | [modules/all.go](modules/all.go), [module/builder.go](module/builder.go), [module/module.go](module/module.go), [module/context.go](module/context.go) |
| Reply variables | [engine/vars.go](engine/vars.go), [engine/scope/token_catalog.go](engine/scope/token_catalog.go), [modules/variables.go](modules/variables.go), [module/vars.go](module/vars.go) |
| Outgoing routing and slash verbs | [engine/outgress_build.go](engine/outgress_build.go), [engine/slash.go](engine/slash.go), [shared slash grammar](../../../internal/domain/outgress/slash.go) |
| Premium voice alert output | [modules/alerts_voice.go](modules/alerts_voice.go), [voice.go](voice.go), [internal/voice/publisher.go](internal/voice/publisher.go) |
| Consumers and retry lanes | [internal/consumer/consumer.go](internal/consumer/consumer.go) |
| Cooldowns/dedup/counters | [engine/cooldown_valkey.go](engine/cooldown_valkey.go), [engine/cooldown_long_marker.go](engine/cooldown_long_marker.go), [engine/cooldown_left.go](engine/cooldown_left.go), [engine/dedup.go](engine/dedup.go), [engine/use_reporter.go](engine/use_reporter.go) |
| Loyalty and watch windows | [engine/loyalty_tick.go](engine/loyalty_tick.go), [engine/loyalty_schedule.go](engine/loyalty_schedule.go), [engine/loyalty_reporter.go](engine/loyalty_reporter.go), [modules/loyalty.go](modules/loyalty.go) |
| Raffles and giveaways | [engine/draw](engine/draw), [modules/draw.go](modules/draw.go), [modules/raffle.go](modules/raffle.go), [modules/giveaway.go](modules/giveaway.go) |
| Play queue | [shared line store and rules](../../../pkg/playqueue) (the dashboard reads the same store), [modules/queue.go](modules/queue.go), [dashboard commands](modules/queue_rpc.go) |
| Duel | [modules/duel.go](modules/duel.go) and its `engine/*_valkey.go` store |
| Song watch (Spotify playback and pending requests) | [Gossip](../../gossip/songs.go), [request client](engine/songqueue_rpc.go) |
| External facts and lookups | `engine/*_rpc.go`, [engine/urlfetch.go](engine/urlfetch.go), [engine/gossip_rpc.go](engine/gossip_rpc.go) |
| Outgoing floor check | [engine/pipeline_output.go](engine/pipeline_output.go): `floorSuppressed`; [internal/moderation](../../../internal/moderation) |
| Speech screening | [engine/speech.go](engine/speech.go): `Screen`; [engine/speech_links.go](engine/speech_links.go) |
| Manual sweep helpers | [engine/nuke.go](engine/nuke.go), [engine/recent.go](engine/recent.go), [engine/recent_valkey.go](engine/recent_valkey.go), [modules/moderation.go](modules/moderation.go) |
| Timer cadence/gates/stops | [engine/timers_valkey.go](engine/timers_valkey.go), [engine/timers_rules.go](engine/timers_rules.go), [engine/timer_vars.go](engine/timer_vars.go) |
| Live state and Twitch rechecks | [engine/live_valkey.go](engine/live_valkey.go), [engine/live_recheck.go](engine/live_recheck.go), [modules/live.go](modules/live.go) |
| Overview activity/chart observers | [activity_observer.go](activity_observer.go), [chatvolume_observer.go](chatvolume_observer.go), [engine/observe.go](engine/observe.go) |

## Inputs, state and outputs

`main` reconciles the Twitch ingress streams it consumes, preserving lane migration
order. Premium and standard lanes share an autoscaling worker pool with a Premium
reserve; receipt-flow mode adds scheduled retry lanes. Read [bus lane mode](../../../pkg/bus/lane_mode.go)
for acknowledgement behavior: `NATS_CONSUME_FLOW=on` enables receipt-flow mode;
unset/off uses explicit acknowledgements. Sesame does not consume the `chat_input`
events that Ingress can hand to external moderation.

`Process` decodes a pooled [lane envelope](../../../internal/domain/event/lane),
records totals, filters bot/self and invalid events, branches on trial provenance,
checks runtime admission, records roster and recent chat, and loads projections.
`runStages` then handles special redemptions, dispatches a solo-chat command, runs
event handlers and runs automations, and the results are emitted.
Projection infrastructure failures and emit failures can return retryable errors;
individual module logic/gate failures are logged and skipped so sibling handlers
are not repeatedly fired. Poison payloads are terminal.

[Projection readers](../../../internal/projection) load module/command/user views
through Valkey and cold-owner RPC. Service cache TTL is bounded. Runtime game,
cooldown, queue and roster stores have different lifetimes from SQL-owned settings.
Timers and stream-live refreshers are wired in `main.go`; check these when behavior
occurs without a viewer command.

Sesame sends request, retract, remove, clear and snapshot commands to
Gossip over `rpc.gossip.spotify.requests`. Stream transitions request a wake.
Gossip owns Spotify playback, skip verification, the durable request queue,
overlay presence and scheduling. Sesame answers `rpc.internal.sesame.song`
for channel settings, stream status and Twitch redemption settlement.
Settlements use the redemption ID as the outgress publication ID.

Outgoing contract is [outgress.Message](../../../internal/domain/outgress/message.go).
Premium/standard lane choice preserves ingress `Regress`; system jobs use the
system subject. Slash verbs are converted to typed actions before final delivery.
Only the template's own text names a verb: when a line so far is just `/` and a
value starting with a letter follows, `tmpl.Token.AppendValue` drops the slash.
Branches, options and fallbacks count as the template's own text.
Variable expansion can call cached RPC readers or the Gossip custom-fetch endpoint;
a bare variable token is not necessarily a pure formatting operation.
The followage and account age readers normalize a login once and use that value both
in the cache key and in the request.

## Premium voice alerts

The alert publisher and voice worker read account settings and link
configuration through Projector's `rpc.internal.projector.overlays.tts.settings`.
Users supplies the monthly allowance and records clip usage. Sesame combines
those inputs with per-alert or chat-command overrides and sends the selected
voice to Gossip.
Every spoken name and message passes `SpeechQueue.Screen` first. A viewer on
the streamer's manual block list (TTS settings) is denied like blocked text;
nothing blocks a viewer automatically. Links are then stripped from the message,
and `moderation.CheckSpeech` applies a fixed floor (hate, explicit sexual acts,
self-harm encouragement, real-world threats, personal data) plus the harassment
and sexual word lists. The policy is the same for every channel; there are no
per-channel moderation sections or term lists.

Chat Alerts controls chat lines and their follow/subscription cooldowns.
A core handler reads the same Alerts row for Premium voice regardless of the
row's enabled flag. Voice reads only viewer messages from cheers and resubs,
using the localized format "{user} said: {message}". Speech checks the per-kind
toggle, live state, cheer threshold, and Users allowance, which requires a
configured overlay link. Sesame applies blocked terms and discards the entire
utterance on a match. It strips control characters and cheermotes from viewer
text. Trial events never enqueue a voice job.

The Dashboard owner action calls [`rpc.voice.test`](modules/voice_test_rpc.go)
to queue a localized cheer sample. It uses the channel's cheer voice and style
and the normal Users allowance and usage recording. It can run while the channel
is offline, with one request per channel every ten seconds.

## Premium speech from chat, rewards and recipes

Three more surfaces queue the same speech jobs, and each needs a Premium channel
in the projection, even where the surface itself is free (`engine.SpeechQueue`):

- `!tts <message>` is an opt-in built-in backed by the `tts` module row. It is
  live-only and takes permission, `cooldown`, `userCooldown`, `maxChars`,
  `prefixName`, `voice`, `style` and `replyDenied` from that row. An off or
  non-Premium channel yields the name to a custom `!tts` command. A viewer
  refused for having no minutes still uses their cooldown.
- The `speak` channel points action reads the redemption text. It follows
  `alerts.ttsLiveOnly` and refunds the redemption when offline, when the text is
  blocked or empty, or when there is no Premium or allowance. Accepted
  redemptions default to fulfill once queued; a later worker refusal cannot refund.
- The `speak` recipe step reads its expanded text. It reports `premium_required`,
  `voice_unavailable` or `speech_blocked` in the run record.

The channel's blocked viewers are refused on all three and on voice alerts. A
recipe checks the viewer who started the run and reports `speech_blocked`; runs
started by the broadcaster, a timer, a countdown or the dashboard skip the list.
When the list cannot be read, nothing is read aloud and the event is not retried
for it: a voice alert is skipped, `!tts` gets the no-minutes refusal, a `speak`
reward is refunded and a recipe step fails. Voice alerts check the live state
before they ask for the list.

These jobs use the kinds `chat`, `reward` and `recipe`, keyed by SHA-256 over the
kind and the event, message or recipe step identity. The originating trace ID
travels in the job for tracing only: a repeated event can carry another one, and a
run taken over by another replica has none.

Sesame deduplicates speech handlers by event identity. Sesame runs the checks
(overlay settings, Users allowance), trims the text to the allowance, resolves the
voice and publishes the job to `gossip.jobs.tts.<user_id>` on the `GOSSIP_JOBS`
work queue, which deduplicates by event ID. Gossip pulls the job, synthesizes,
stores the clip, records usage and publishes the overlay event. Sesame has no
worker and never calls `tts.synthesize`.
A voice alert's job ID is its originating trace ID or, without one, the first 32 hex
characters of SHA-256 over the event ID or, when absent, the notification message ID.
Gossip logs `voice job delivered` or `voice job dropped` with `trace.id`, rate
limits use the returned retry delay when given, and unavailable replies retry
after two seconds. The clip's object metadata preserves duration and usage
across delivery retries.
Users records usage by job ID. The overlay stream deduplicates the
playback event by the same ID. Clips and playback events expire after five
minutes in the gateway's NATS account. Sesame has a separate writer role
in that account.

`SESAME_TTS_ENABLED` starts background provisioning of the gossip job queue and overlay
storage. Failed attempts log a warning and retry with jittered exponential
backoff capped at 30 seconds. Replicas can provision concurrently and reuse
existing streams and clip storage. Chat processing continues during retries.
Alert speech skips with reason `unavailable` until provisioning and worker
subscription succeed.

## Invariants and pitfalls

- `modules.All` order is meaningful: registry command collisions are first-wins.
  Raffle owns standalone `!join`; queue remains reachable through `!queue join`.
  Channel points, lights, song requests and the play queue stay before
  `Automations`: they set `Redeemed.Settled`, which stops a refusing recipe from
  refunding the redemption, and `Redeemed.Refunded`, which keeps reward recipes
  from starting on it. Both marks last for one delivery, so a recipe can still
  refund or start on a redelivered redemption the page already settled.
- Recipes on one reward share an in-memory count, and the last one to refuse sends
  the refund, also after a queue wait. A saved waiter keeps only whether another
  sharer was still open at that moment, so after a takeover the refund is not sent
  when the others refuse later.
- Add a module to the assembly list and its variables to the appropriate catalog;
  reserve existing command spellings and public namespaces.
- Every `!cmd` verb reads its target through `cmdTarget`, which strips the name
  until `tmpl.NormalizeName` leaves it unchanged, so the name looked up is the
  name the commands service stores. `!cmd add` uses the insert-only `restore`
  verb and answers `cmd.err.exists` when the name is taken.
- `!cmd edit`, `!cmd perm` and `!cmd remove` refuse a command whose level is above the chatter's own
  (`cmd.err.above_level`).
- `!cmd` edit, enable, disable, perm and remove send the command id and revision of
  the projected copy they read, so the commands service applies them to that version
  only. When the command changed, moved or was deleted since, chat gets
  `cmd.err.updating` and nothing is written; this also answers a second edit typed
  before the projection shows the first. The service applies a request without an id
  to whatever command holds the name, so `CommandsRPC` refuses a copy without an id
  the same way instead of sending it. A stream start hydrates that copy with its id.
- Pooled envelopes/contexts/outputs must not be retained after their invocation.
  A recipe run that waits (a Wait step, a queue, a slow segment) goes on with the
  copy `detachEnvelope` makes, so an envelope field that a step or a variable reads
  must be copied there.
- `floorSuppressed` checks chat/announcement/pin output, whisper messages, poll and
  prediction titles with their choices, and the clip and channel update values
  outgress repeats in chat, through the shared `internal/moderation.CheckFloor`,
  which matches whole words and listed hosts whatever punctuation or line break
  touches them. It suppresses the bot's own output and never acts on a viewer.
  Preserve checks after expansion.
  Announcements (in `capEmitText`) and the whisper, poll and prediction steps are
  cut to the `outgress.Max*Runes` limits before the check, so the checked text is
  the delivered text. `capEmitText` also cuts each chat line to
  `validate.MaxResponseLineLength` bytes, alone or in a batch.
- Trial processing skips refunds, exercises handlers and
  marks outputs (including batch children) with trial origin/generation before
  publication. Outgress refuses tagged output; preserve this provenance.
- `!nuke` has a moderator-gated local sweep implementation and fixtures, but
  current `buildDeps` does not wire `Deps.Nuke`; the registered command returns
  quietly when nil. `SESAME_NUKE` being parsed does not prove runtime wiring.
- A `stream.offline` is a claim, not a fact: Twitch can dispatch a restarted
  stream's old offline after the new online. Each applied offline is rechecked
  against Helix twice while the channel stays offline, and a cold read that
  finds a projected offline rechecks at most once per window.
- That correction only changes the stored live state; no `stream.online` follows it.
  A giveaway paused while offline, and the claim clock of a drawn one, therefore read
  the stored state again every minute (`pausePoll` in [engine/draw](engine/draw)). A
  paused open giveaway expires 48 hours after it opened, however often it is read, so
  it never outlives the `live.VerTTL` version stamp that shows the stream went offline.
- Recipe output sent outside an incoming event (queued runs, steps after a Wait,
  timers, countdowns, runs by name) goes through `detachedEmit`, which stamps the
  channel's current admission and sends nothing while the channel is stopped. A
  run that waits remembers the admission it started waiting with, also across a
  takeover, and does not go on once that changed; only the refund of its reward
  uses the current one, and held lights are still put back. Waking a dormant
  channel starts a new generation too, so a run that waits while the channel is
  dormant is not tied to it.
- Deleting a recipe or turning it off also ends its runs still waiting in a queue
  (`recipeGone`): they finish as `recipe_changed` with their reward refunded. An
  edited recipe, or one that cannot be read at that moment, still takes its turn.
  Steps after a Wait go on, because they may put lights or chat modes back. A
  takeover by another replica ends any saved run whose recipe is gone or edited.
- A finished countdown is delivered once each of its recipes has run, also when a
  run ended as failed. Only a run that could not be carried out is retried: an
  unread condition, a store or queue error, a panic, a checkpoint or a publish error.
- Skip recent winners (`engine.RecentWinners`) serves both the draw and `!check`.
  It reads the channel's live giveaways first, then the stored winner rows, so a
  round finishing between the two reads is still seen. In a live giveaway a `won`
  or `claimed` slot counts, also while the claim is pending; refused, rerolled,
  timed out and ended slots do not. The giveaway being checked is left out.
- A recipe's POST body written as a JSON object or list is expanded field by field
  (`expandBody`): each quoted string is filled and quoted again, so typed text stays
  in its field, while written numbers, key order and spacing stay as they are. An
  unquoted token such as `{"n":{count}}`, also nested or next to written digits, is
  inserted as it is while its value is empty or plain JSON values (`5`, `1,2`), and
  is quoted as one string otherwise. A value holding `{`, such as a JSON object, is
  always quoted as one string. Tokens at the same nesting depth are read in one pass
  over all fields, so a fetch two fields share there runs once. Any other body is
  expanded as plain text.
- A counter's live value in Valkey starts only from a stored value Loyalty answered
  with. When that read fails, `CounterBump` writes no key, still reports the delta
  and returns `known=false`, so the caller shows no number and the next bump reads
  the stored value again. A failed scope lookup counts nothing and returns the error.
- A recipe's Spend points step is the one points step without `once`: its keyed
  `balance.debit` returns the stored outcome, so a redelivered event runs the same
  branch again. Inside it, the steps with `once` keep it, while the countdown steps and
  `speak` have none: the Modules service and the voice queue recognize a repeat by its
  id. An unanswered debit is asked again at once with the same key and then fails the
  delivery; a debit Loyalty refuses for good does not. `random_pick`, Chance, the random
  text and math steps and the `{random}` and `{choice}` tokens all roll through
  `actionExec.roll`, so a redelivery gets the same results. The debit key, the countdown
  operation ids, the spoken line ids and the rolls start from `AutomationRun.eventKey`,
  never from `replayKey`: a parallel path that pauses gets a replay key of its own, and a
  slow step can pause it on one delivery and not on the next. Publication ids stay on
  `replayKey`, which keeps paused paths apart. A run without an event identity has no key
  that lasts. A cooldown or points condition, at the top of the recipe or in an If around
  the step, can still refuse the redelivered run before it reaches Spend points; the
  branch is then not repeated. Adding or setting points and counters has no key, so those
  steps keep `once` and count a store error as done.
- A duel's stake is stored in the round (`DuelState.Pledge`) before its points move, then
  taken with a `balance.debit` keyed `duel:stake:<event identity>`, and only then seated or
  played. A command that stops or gets no answer returns its error and leaves the pledge:
  the next command on that duel or its deadline repeats the same debit and finishes the
  stake, so an error refunds nothing. An accept is finished only by the challenged viewer
  or the deadline; until then Join, Decline and Cancel answer busy. A refused opening stake
  removes the round, any other refused stake only removes its pledge. A chat message is
  recorded together with its pledge (`CASDocument.UpdateOnce`), so one that comes back
  after its round ended stakes nothing and opens nothing. Chat gets `duel.err` for it, and
  for a stake Loyalty refuses for good.
- A duel's result is stored in the round (`DuelState.Result` and `Owed`) before any
  point moves, and never changes after that. Each payment is a `balance.credit` with
  the key `duel:<opened at>:<viewer id>`, and the round closes only once every one of
  them is answered. A failed payment or close arms the deadline again, and its expiry
  pays the same result without a new draw. Until then Open, Join, Accept, Decline and
  Cancel answer busy, and chat gets no result from the expiry. A payment Loyalty
  refuses for good is logged and does not hold the round open. A pot seat stored
  without a viewer id cannot be paid, so it is not counted, drawn or refunded.
- A gamble's `balance.wager` has no key, so it is never asked again. When it gets an error
  or no answer, `settle` logs that and returns nil: the `gamble:wager` effect counts as
  done and chat gets no result for that bet. The balance read, the cooldown and the roll
  come before it, and their errors still fail the delivery, so the message comes back.
  Only a pod that stops before the effect is recorded can wager the same message again.
- `!points` and `!setpoints` ask Loyalty once. `balance.add`, `balance.set` and
  `balance.transfer` have no key, so on an error or no answer chat gets
  `loyalty.counter.err` and the `padjust` effect counts as done. As with a gamble, only a
  pod that stops before that is recorded can move the points again. `balance.credit` and
  `balance.debit` do not fit: a removal stops at zero where a debit is refused, and a gift
  changes two balances in one transaction. Errors before the effect starts still fail the
  delivery; a failed name lookup is answered as an unknown user.
- `!skip` and removing a song request act once too. When the queue cannot be read after a
  skip was sent, chat gets `songqueue.next.pending`; when a removal gets an error or no
  answer, chat gets `songqueue.err.upstream`. Adding a request carries an id made from the
  event and clearing the queue has the same result twice, so both still fail the delivery.
- `!queue next`, `rotate`, `pick`, `remove` and `move` change the play queue once. A second
  run calls another group, and a spot number names another viewer after the first run, so on
  an error or no answer chat gets `loyalty.counter.err` and the `queue` effect counts as done.
  Looking the viewer up comes first and still fails the delivery. So do joining, leaving,
  adding, opening, closing, clearing and shuffling, where a second run is harmless.
- Publication IDs alone do not make broker publication replay-safe; inspect current
  [bus publisher semantics](../../../pkg/bus/publish.go) before changing retries.

## Local verification

Go belongs to the repository root module; run these from the repository root:

```sh
go test ./app/twitch/sesame/...
go test ./app/twitch/sesame/engine -run 'Pipeline|Speech|Trial|Dedup'
go test ./internal/moderation/...
go test ./app/twitch/sesame/modules ./app/twitch/sesame/engine/scope
```

Some Valkey suites start a disposable local server; inspect individual fixtures
before assuming a skipped integration test proves store behavior.
`go run ./app/twitch/sesame` requires NATS/Valkey/RPC dependencies from configuration.
For a reply-variable change, use catalog golden tests and the corresponding module
and scope tests; for a command change, cover gate, routing and expanded output.
