---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Loyalty
description: "Gère les soldes de fidélité, le temps de visionnement et les compteurs des chaînes."
docType: reference
---

## Responsabilités

Il consomme les événements de gains et de compteurs ainsi que ceux du cycle de vie des comptes. Un consommateur de temps de visionnement applique les gains ; les RPC exposent les opérations et lectures. Projector maintient des vues dérivées des compteurs en direct.

## Interfaces

Le préfixe RPC par défaut est `rpc.loyalty`. Le service consomme les événements de gains, de compteurs et du cycle de vie des comptes.

Les événements de gains et de compteurs arrivent sur des partitions ordonnées. Chaque transaction SQL applique un lot et avance la position enregistrée dans le flux pour son sujet ; le lot est acquitté après la validation. Lors d’une nouvelle livraison, les événements situés à cette position ou avant sont ignorés. Les sujets non partitionnés `data.loyalty.earned` et `data.loyalty.counters` sont encore consommés de la même façon. Les gains de visionnement utilisent une boîte d’envoi Valkey distincte ; déduplication et crédit sont persistés ensemble, et une erreur laisse la livraison en attente.

`counter.import` prévisualise ou applique l’importation de valeurs pour les compteurs par spectateur et par spectateur et commande. Il crée les entrées manquantes et renvoie les valeurs existantes sans les remplacer. Le tableau de bord exige un accès propriétaire ; les délégués ne peuvent donc pas l’utiliser.

## État et dépendances

SQL conserve les soldes, les compteurs et leurs positions dans le flux ; Valkey participe à la boîte d’envoi des gains de visionnement et au cache des soldes.

## Comportement en cas d’échec

Une transaction en échec ne modifie ni les effets ni la position ; le lot est donc livré à nouveau. Une erreur de gain de visionnement laisse la livraison en attente.

## Code

Source : [app/db/loyalty/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/db/loyalty). Voir `main.go`, `repository/`, `rpc/` et `internal/watchtime/`.

## Validation

Depuis la racine, exécuter `go test ./app/db/loyalty/... ./internal/watchtime/...`.
