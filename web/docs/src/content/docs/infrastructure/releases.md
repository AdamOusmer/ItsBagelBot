---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Release code
description: How the release train turns a main commit into pinned deployable artifacts.
docType: explanation
---

This repository holds the shared release contract, deployment manifests, and image pins.

## Contract and stages

`internal/domain/rpc/deploy` defines the run kinds (`release`, `hotfix`, `bump`, `rollback`, and `reapply`), stage states, outputs, and failures. `StagesFor` maps each kind to an ordered list of stages.

```mermaid
flowchart LR
    Request["Release request"] --> Preflight["Validate inputs and ancestry"]
    Preflight --> Build["Applicable merge, tag and build stages"]
    Build --> Digests["Resolve image digests"]
    Digests --> Pins["Merge artifact pins into main"]
    Pins --> Promote["Fast-forward deploy to main commit"]
    Promote --> Flux["Flux reconciles tracked resources"]
```

`release` and `hotfix` include `preflight`, `merge_prs`, `changelog`, `tag`, `release`, `build`, `digests`, `pin_pr`, and `promote`. `bump` omits changelog, tag, and release. `rollback` runs `preflight`, `pin_pr`, and `promote`. `reapply` runs `preflight` and `promote`.

## The branch contract

`main` owns artifact pin changes. `deploy` points to a `main` commit and advances by fast-forward. Rollback adds a new pin change on `main` and promotes that commit. Direct edits to `deploy` break traceability to reviewed source and pins.

## Verification

Run the contract and pin checks from the repository root:

```sh
go test ./internal/domain/rpc/deploy/... ./deploy/k8s/...
```

A completed promotion advances Git state. Flux reconciliation is a separate outcome to verify on the cluster.

Source: [deploy contract](https://github.com/AdamOusmer/ItsBagelBot/tree/main/internal/domain/rpc/deploy), [Flux manifests](https://github.com/AdamOusmer/ItsBagelBot/tree/main/deploy/flux), [Kubernetes manifests](https://github.com/AdamOusmer/ItsBagelBot/tree/main/deploy/k8s).
