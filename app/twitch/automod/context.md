# Standalone AutoMod context (unimplemented)

This directory is a documentation placeholder for a potential standalone Twitch
AutoMod app. For the implemented owners see the [app map](../../../CONTEXT-MAP.md).

## Current status

There is no executable, container build, runtime configuration or deployment here
in the merged source. The earlier Go moderation engine in Sesame has been removed,
so nothing in this repository scores incoming chat or acts on viewers
automatically. A branch or local working copy can contain a different
implementation; verify its source and deployment before describing it here.

Twitch Ingress can hand admitted trial chat to an external moderation service.
That handoff is optional and one-way: the bot receives no decision, and a
successful publication does not confirm enforcement. The
[AutoMod page](../../../web/docs/src/content/docs/microservices/automod.md)
describes its contract and failures.

## Vocabulary

- **AutoMod:** assessment of incoming chat. Only the trial handoff exists here.
- **`chat_input`:** the event Ingress builds for each valid trial message.
- **Floor:** shared immutable content rules, checked against outgoing replies.
- **Manual sweep:** moderator-requested recent-chat match, implemented by `Nuke`.

## Navigate the existing implementation

| Concern | Actual source |
| --- | --- |
| Trial handoff and admission | [trial_admission.ex](../ingress/lib/ingress/trial_admission.ex), [automod_trial_lane.ex](../ingress/lib/ingress/automod_trial_lane.ex), [pipeline.ex](../ingress/lib/ingress/pipeline.ex): `trial_chat_input/3` |
| Shared normalization, floor, lexicon and speech rules | [internal/moderation](../../../internal/moderation) |
| Outgoing reply check | [pipeline_output.go](../sesame/engine/pipeline_output.go): `floorSuppressed` |
| Speech screening | [speech.go](../sesame/engine/speech.go): `Screen` |
| Manual sweep and retained chat | [nuke.go](../sesame/engine/nuke.go), [recent.go](../sesame/engine/recent.go), [recent_valkey.go](../sesame/engine/recent_valkey.go) |
| Twitch moderation executor | [outgress context](../outgress/context.md), [worker actions](../outgress/internal/worker/actions.go) |

## Existing limits to preserve

`Nuke` helpers and tests exist, but current production `buildDeps` does not assign
`Deps.Nuke`; the registered command returns when that dependency is nil.
Outgoing floor checks are in Sesame; Outgress has no independent final text guard.
Trials mark generated output for Outgress refusal.

## Focused verification

From the repository root:

```sh
go test ./internal/moderation/...
go test ./app/twitch/sesame/engine -run 'Nuke|Recent|Speech'
```

From `app/twitch/ingress`:

```sh
mix test test/automod_trial_lane_test.exs test/trial_chat_input_test.exs
```

There is no app-local build or run command for this placeholder. When a standalone
implementation is introduced, replace this guide with source-verified contracts,
ownership, navigation and checks in the same change.
