---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Dashboard
description: "Provides broadcaster onboarding, configuration, account management and public channel pages."
docType: reference
---

## Responsibilities

The dashboard is a Go server that renders Svelte 5 pages through Inertia. Its handlers call owning services over RPC. Delegates operate permitted sections of a broadcaster’s board, and staff can inspect it through view-as. The dashboard does not execute bot commands.

## Interfaces

Routes are registered in `routes/web.go`, with one package per resource under `handlers/`. `middleware/guard.go` checks the account and delegation state, and limits a delegate to the sections they were granted. Module, command, counter and overlay actions validate inputs and call their data owners.

The Overview greeting uses the Studio scene. Quick actions lead to the editors. Studio opens the Chatbox at `/overlays/widget`, the song queue at `/overlays/songqueue` and Powered by Bagel at `/overlays/powered`. The song queue and Powered by Bagel editors reuse a draft only when both the overlay ID and its revision match.

## State and dependencies

Data services own configuration and account state. `web/console/` supplies the session, RPC, OAuth and form code shared with Admin. Kit supplies shared catalogs and client helpers, while UI supplies reusable presentation.

## Failure behavior

A missing, banned or revoked account loses its session before a protected route acts. A delegate whose grant was removed leaves the board. A write prepared for a different board returns a conflict instead of changing the current one.

## Code map

Source: [web/dashboard/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/web/dashboard). See `main.go`, `bootstrap/`, `routes/web.go`, `middleware/`, `handlers/`, `services/` and `resources/js/pages/`. Shared server code is in [web/console/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/web/console) and shared product definitions are in `web/kit/`.

## Validation

From `web/dashboard/`, run `go test ./...`, then `npm ci`, `npm run check`, `npm test` and `npm run build`. Session and feature tests skip unless `VALKEY_TEST_ADDR` points to a Valkey instance. The [dashboard README](https://github.com/AdamOusmer/ItsBagelBot/blob/main/web/dashboard/README.md) covers local setup.
