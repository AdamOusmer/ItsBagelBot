---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Twitch ingress
description: "Reçoit les notifications Twitch EventSub au moyen d’un Conduit et de sessions WebSocket supervisées."
docType: reference
---

## Responsabilités

Ingress normalise et dirige les événements vers Sesame et les autres consommateurs. Il regroupe les messages ordinaires répétés en conservant les expéditeurs ; les commandes évitent ce regroupement. Les événements de diffusion utilisent aussi une voie dédiée. Sesame gère les comportements et Outgress les effets Twitch et les inscriptions.

## Interfaces

Les sujets d’événements historiques sont `twitch.ingress.event.{premium,standard,stream}`. La recherche du statut utilise par défaut `rpc.broadcaster.status.get` et les invalidations `cache.invalidate.status`.

Les sessions transmettent les notifications à un répartiteur borné. Le pipeline vérifie l’événement, choisit une voie et publie l’enveloppe partagée. L’admission d’une publication ne constitue pas un acquittement JetStream. Les événements de début et de fin de diffusion sont publiés sur la voie dédiée et sur la voie ordinaire, selon l’admissibilité de la chaîne. Le statut vient d’une RPC et non de la base d’un autre service.

Lorsqu’un overlay Chatbox est ouvert pour une chaîne, Ingress copie le chat de cette chaîne vers `chat.premium.<channel>` ou `chat.standard.<channel>` avant le regroupement. La [passerelle de contrôle](/fr/microservices/controls-gateway/) renouvelle un bail de présence qui énumère les chaînes suivies. Les suppressions de messages, les effacements par utilisateur et les effacements du chat vont seulement vers `chat.moderation.<channel>` ; ils n’entrent jamais dans les voies du bot. Les chaînes d’essai ne sont jamais copiées. Un transfert distinct et facultatif envoie le chat d’essai à la [modération externe](/fr/microservices/automod/).

```mermaid
flowchart LR
  Twitch --> Shard --> Dispatcher --> Pipeline
  Pipeline --> Squash --> Lane[Voie événement]
  Pipeline --> Stream[Voie diffusion]
  Pipeline --> Chat[Copies du chat]
```

## État et dépendances

Ingress gère le Conduit et les sessions de shards. Il obtient le statut des chaînes par RPC.

## Comportement en cas d’échec

L’admission locale à la publication est distincte de l’acquittement de stockage JetStream. Les copies du chat sont transmises au mieux : les copies périmées sont abandonnées, la copie cesse à l’expiration du bail de présence, et aucun de ces cas ne retarde les voies du bot.

Chaque connexion de publication utilise un délai de reconnexion choisi entre 251 et 500 ms. Tant que la connexion manque, le processus vérifie toutes les 100 ms s’il peut rétablir son abonnement aux accusés de réception. Pour un envoi individuel, un refus explicite permet un nouvel essai dans la limite prévue. Si la réponse manque ou reste ambiguë, le processus ne renvoie pas l’événement car le courtier a pu l’accepter.

## Code

Source : [app/twitch/ingress/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/twitch/ingress). Voir `lib/ingress/application.ex`, `pipeline.ex`, `shard_session.ex`, `squash.ex`, `chat_fork.ex`, `chat_presence.ex` et `nats/` ; l’enveloppe partagée est dans `internal/domain/event/lane/lane.go`.

## Validation

Depuis `app/twitch/ingress/`, exécuter `mix test`. Voir `lib/ingress/nats/publisher/` pour les réponses du courtier et `test/` pour les cas ciblés.
