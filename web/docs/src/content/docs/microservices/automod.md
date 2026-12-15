---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: AutoMod
description: Optional handoff of admitted trial chat messages from Ingress to external moderation.
docType: reference
---

## Responsibilities

Ingress can copy admitted trial messages to an external service. Sesame no longer runs the legacy moderation engine. A successful handoff does not confirm enforcement.

## Contract and failures

When a subject is configured, `TrialAdmission` calls `AutomodTrialLane`. Before message coalescing, `Pipeline.trial_chat_input/3` creates one `chat_input` event per valid message and partitions it by channel. Invalid or oversized inputs produce no copy.

Overload and publication failures increment `Trial/AutomodLaneDropped`. Regular chat dispatch proceeds without waiting for a moderation decision.

## Sources and validation

See [the Ingress source](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/twitch/ingress/lib/ingress), particularly `trial_admission.ex`, `automod_trial_lane.ex` and `pipeline.ex`. From `app/twitch/ingress`, run `mix test test/automod_trial_lane_test.exs test/trial_chat_input_test.exs` to exercise the handoff.
