---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Admin
description: "Provides the staff console for accounts, ingress, access, notifications and operational workflows."
docType: reference
---

## Responsibilities

Admin is a Go server that renders Svelte 5 pages through Inertia. Its actions authorize operators and call owning services. Network access and active staff authorization are separate checks; authorization failures must not be treated as success.

## Interfaces

`middleware/staff.go` requires a session on every non-public route, then rechecks active staff through the Users service. A denied check ends the session. `access/access.go` defines the permission keys and roles that protected actions enforce. Giveaway operations and deploy workflows call their owners; an unavailable backing service is not evidence of success.

## State and dependencies

Users and other backing services own business state. `web/console/` provides the server code shared with the dashboard; Kit and UI provide shared client code.

## Failure behavior

Authorization is rechecked server-side. A backing-service failure is not a successful operation.

## Code map

Source: [web/admin/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/web/admin). See `main.go`, `middleware/staff.go`, `access/`, `actions/`, `handlers/`, `services/` and `resources/js/pages/`.

## Validation

From `web/admin/`, run `go test ./...`, then `npm ci`, `npm run check`, `npm test` and `npm run build`.
