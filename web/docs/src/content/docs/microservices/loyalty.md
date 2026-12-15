---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Loyalty
description: "Owns viewer loyalty balances, watch time and channel counters."
docType: reference
---

## Responsibilities

It consumes earned and counter events and handles user lifecycle events. A watchtime consumer applies awards; RPCs expose owner operations and reads. Projector maintains derived live counter views.

## Interfaces

The default RPC prefix is `rpc.loyalty`. The service consumes earned and counter events as well as user lifecycle events.

Earned and counter events arrive on ordered partitions. Each SQL transaction applies a batch and advances the stored stream offset for its subject, and the batch is acknowledged after the commit. Events at or below the stored offset are skipped on redelivery. The unpartitioned subjects `data.loyalty.earned` and `data.loyalty.counters` are still consumed the same way. Watch awards use a separate Valkey outbox; deduplication and credit commit together, and errors leave delivery pending.

`counter.import` previews or applies imported values for viewer and per-viewer command counters. It creates missing entries and returns existing values without overwriting them. The dashboard requires owner access for it, so delegates cannot use it.

## State and dependencies

SQL owns balances, counters and their stream offsets; Valkey supports the watch-award outbox and cached balances.

## Failure behavior

A failed transaction changes neither the effects nor the offset, so the batch is delivered again. Watch-award errors leave delivery pending.

## Code map

Source: [app/db/loyalty/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/db/loyalty). See `main.go`, `repository/`, `rpc/`, and `internal/watchtime/`.

## Validation

Run `go test ./app/db/loyalty/... ./internal/watchtime/...` from the repository root.
