---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Code des releases
description: Comment le train de release transforme un commit de main en artefacts déployables épinglés.
docType: explanation
---

Ce dépôt contient le contrat de release partagé, les manifestes de déploiement et les empreintes d’images épinglées.

## Contrat et étapes

`internal/domain/rpc/deploy` définit les types de run (`release`, `hotfix`, `bump`, `rollback` et `reapply`), les états d’étape, les sorties et les échecs. `StagesFor` associe chaque type à une liste ordonnée d’étapes.

```mermaid
flowchart LR
    Request["Demande de release"] --> Preflight["Valider les entrées et l’ascendance"]
    Preflight --> Build["Étapes applicables de fusion, tag et build"]
    Build --> Digests["Résoudre les empreintes d’images"]
    Digests --> Pins["Fusionner les références d’artefacts dans main"]
    Pins --> Promote["Avancer deploy jusqu’au commit main"]
    Promote --> Flux["Flux réconcilie les ressources suivies"]
```

`release` et `hotfix` incluent `preflight`, `merge_prs`, `changelog`, `tag`, `release`, `build`, `digests`, `pin_pr` et `promote`. `bump` omet changelog, tag et release. `rollback` exécute `preflight`, `pin_pr` et `promote`. `reapply` exécute `preflight` et `promote`.

## Contrat des branches

`main` porte les modifications des références d’artefacts. `deploy` pointe vers un commit de `main` et avance par fast-forward. Un rollback ajoute une nouvelle modification des références sur `main` et promeut ce commit. Une modification directe de `deploy` rompt la traçabilité vers le code source et les références examinés.

## Vérification

Exécutez les tests du contrat et des empreintes depuis la racine du dépôt :

```sh
go test ./internal/domain/rpc/deploy/... ./deploy/k8s/...
```

Une promotion terminée avance l’état Git. La réconciliation par Flux est un résultat distinct à vérifier sur le cluster.

Sources : [contrat de déploiement](https://github.com/AdamOusmer/ItsBagelBot/tree/main/internal/domain/rpc/deploy), [manifestes Flux](https://github.com/AdamOusmer/ItsBagelBot/tree/main/deploy/flux), [manifestes Kubernetes](https://github.com/AdamOusmer/ItsBagelBot/tree/main/deploy/k8s).
