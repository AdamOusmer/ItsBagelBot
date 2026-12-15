---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Sesame
description: "Processes Twitch events, built-in modules, custom commands, timers and replies."
docType: reference
---

## Responsibilities

Ingress delivers normalized events; Sesame resolves settings and commands through projections and RPC, applies gates and publishes typed actions to Outgress. Trial events exercise processing with output suppressed. Sesame does not score incoming chat; [AutoMod](/microservices/automod/) covers the optional handoff from Ingress. Completed outgoing replies pass a content check built on `internal/moderation/`, and text bound for speech has its own screening.

## Interfaces

Ingress supplies normalized lane envelopes; Sesame publishes typed `internal/domain/outgress` messages to the appropriate Twitch Outgress lane.

The pipeline decodes the event, checks eligibility and runtime admission, resolves channel projections, then runs its stages: built-in and custom commands, event handlers and automations. It expands variables and publishes described outputs. The registry in `modules/all.go` defines available handlers; each channel still controls its settings. Stream lifecycle followups use a bounded per-broadcaster sequencer; overflow runs inline and does not preserve FIFO order. Trial-origin outputs are suppressed.

```mermaid
flowchart LR
  Event --> Pipeline --> Gate[Settings and gates]
  Gate --> Handler --> Reply[Expand reply]
  Reply --> Safety --> Outgress
```

## State and dependencies

Settings and commands come from projections and owner RPCs; Sesame does not own their SQL schemas.

## Failure behavior

Trial output is suppressed. Sequencer overflow runs inline and does not retain per-broadcaster FIFO order.

## Code map

Source: [app/twitch/sesame/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/twitch/sesame). See `main.go`, `engine/pipeline.go`, `engine/dispatch.go`, `engine/pipeline_output.go`, `engine/speech.go`, and `modules/all.go`.

## Validation

Run `go test ./app/twitch/sesame/... ./internal/moderation/...` from the repository root. See `engine/pipeline.go` and `internal/consumer/` for processing and retry boundaries.
