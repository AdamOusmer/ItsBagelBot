---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Commands
description: "Owns custom commands, aliases, use totals, external fetch definitions and sealed keys."
docType: reference
---

## Responsibilities

Sesame reads command settings through projections or owner RPC. Gossip resolves fetch definitions and keys when needed; projected configuration must not expose decrypted credentials. Changes emit command events for Projector.

## Interfaces

The default RPC prefix is `rpc.commands`. Concurrent upserts can share one transaction, and each caller waits for the commit: success means the change is stored. Rename and delete use their own transactions. A durable consumer records `data.commands.used`, committing its batch receipt and increment together before acknowledgement. Account deletion removes owned commands and fetch credentials subject to the deletion cutoff.

## State and dependencies

Commands owns its schema; Projector and Gossip consume its views and internal RPCs.

## Failure behavior

An upsert that cannot commit within its budget returns an error instead of reporting acceptance. Use-count receipt and increment commit together, so a redelivered batch does not count again.

## Code map

Source: [app/db/commands/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/db/commands). Start at `main.go`, `rpc/`, `repository/`, and `ent/schema/`.

## Validation

Run `go test ./app/db/commands/...` from the repository root.
