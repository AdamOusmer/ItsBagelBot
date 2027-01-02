---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Sesame
description: "Traite les événements Twitch, les modules intégrés, les commandes personnalisées, les minuteries et les réponses."
docType: reference
---

## Responsabilités

Ingress transmet les événements normalisés ; Sesame résout la configuration par projection et RPC, applique les conditions et publie des actions typées pour Outgress. Les événements d’essai sont traités sans sortie. Sesame n’évalue pas les messages entrants ; [AutoMod](/fr/microservices/automod/) décrit le transfert facultatif depuis Ingress. Les réponses sortantes complètes passent une vérification de contenu fondée sur `internal/moderation/`, et le texte destiné à la synthèse vocale a son propre filtrage.

## Interfaces

Ingress fournit les enveloppes normalisées ; Sesame publie les messages typés `internal/domain/outgress` sur la voie Twitch Outgress appropriée.

Le pipeline décode l’événement, vérifie son admissibilité, résout les projections de la chaîne, puis exécute ses étapes : commandes intégrées et personnalisées, handlers d’événements et automatisations. Il développe les variables et publie les sorties décrites. Le registre `modules/all.go` définit les handlers disponibles ; chaque chaîne garde le contrôle de ses réglages. Un séquenceur borné traite les suites des événements de diffusion par chaîne ; en cas de débordement, le traitement en ligne ne conserve pas l’ordre FIFO. Les sorties issues des essais sont supprimées.

```mermaid
flowchart LR
  Event[Événement] --> Pipeline --> Gate[Réglages et conditions]
  Gate --> Handler --> Reply[Développer la réponse]
  Reply --> Safety[Vérification] --> Outgress
```

## État et dépendances

Les réglages et commandes proviennent des projections et RPC des propriétaires ; Sesame ne possède pas leurs schémas SQL.

## Comportement en cas d’échec

Les sorties d’essai sont supprimées. En cas de débordement du séquenceur, le traitement en ligne ne conserve pas l’ordre FIFO par chaîne.

## Code

Source : [app/twitch/sesame/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/twitch/sesame). Voir `main.go`, `engine/pipeline.go`, `engine/dispatch.go`, `engine/pipeline_output.go`, `engine/speech.go` et `modules/all.go`.

## Validation

Depuis la racine, exécuter `go test ./app/twitch/sesame/... ./internal/moderation/...`. Voir `engine/pipeline.go` et `internal/consumer/` pour le traitement et les reprises.
