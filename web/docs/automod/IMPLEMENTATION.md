<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved.
     Proprietary. No license granted. See LICENSE.md. -->
# AutoMod: implementation status

This is an authoring note, not a rollout plan. The Go moderation engine that used to run in Sesame has been removed, and `app/twitch/automod/` is a placeholder with no executable. A deployment manifest or a separate branch does not establish that a moderation service is running.

## Current implementation

- Twitch Ingress can copy admitted trial chat to an external moderation service. `TrialAdmission` calls `AutomodTrialLane` when a subject is configured, and `Pipeline.trial_chat_input/3` builds one `chat_input` event per valid message before squashing. No decision returns to the bot.
- Sesame does not score incoming chat. It checks its own outgoing replies in `app/twitch/sesame/engine/pipeline_output.go` and screens text bound for speech in `app/twitch/sesame/engine/speech.go`. Both use the shared rules in `internal/moderation/`.
- Twitch Outgress executes typed moderation actions but does not provide an independent final text guard. It refuses output marked as trial.
- Manual `Nuke` helpers and tests exist, but current production `buildDeps` does not assign `Deps.Nuke`; the registered command returns when that dependency is nil.

For ownership and current caveats, see `app/twitch/automod/context.md`, `app/twitch/ingress/context.md` and `app/twitch/sesame/context.md`. The published page is `web/docs/src/content/docs/microservices/automod.md`, with its French counterpart.

## Future work

A standalone implementation, new model or enforcement rollout would be a proposal, not a description of the current system. Establish its contracts, migration, safety evaluation and operational evidence in the change that implements it. Do not infer live precision or capacity from an old shadow experiment.

From the repository root, focused checks include:

```sh
go test ./internal/moderation/...
go test ./app/twitch/sesame/engine -run 'Nuke|Recent|Speech'
```

From `app/twitch/ingress`:

```sh
mix test test/automod_trial_lane_test.exs test/trial_chat_input_test.exs
```
