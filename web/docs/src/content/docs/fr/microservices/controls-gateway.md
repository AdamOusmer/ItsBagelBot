---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Passerelle de contrôle
description: "Sert les sources navigateur OBS pour la synthèse vocale et les overlays visuels."
docType: reference
---

## Responsabilités

La passerelle sert les sources navigateur OBS sur
`https://overlay.itsbagelbot.com` : la voix à `/tts#<token>` et les overlays
visuels, dont les demandes de musique et Chatbox, à `/o#<token>`. Elle transmet
les mises à jour aux pages ouvertes et n’exécute aucun comportement du bot. Le
[service Overlays](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/db/overlays)
émet, renouvelle et révoque les jetons.

## Interfaces

La page vocale échange son fragment contre un cookie signé à
`POST /tts/session`. `GET /tts/events` transmet les événements audio et
`GET /tts/clip/<event_id>` diffuse le fichier WAV associé à l’utilisateur de la
session. Les overlays visuels envoient leur jeton dans l’en-tête d’autorisation
de chaque requête : `/o/doc` renvoie le document de l’overlay et `/o/events`
ouvre son flux de mises à jour. Les pages répondent par les routes `ack`,
`progress` et `shown`. `/powered` sert la page Powered by Bagel et ses fichiers.

Les sources Chatbox reçoivent aussi le chat en direct. La passerelle s’abonne
aux sujets `chat.*` d’une chaîne tant qu’une Chatbox est ouverte pour celle-ci,
et renouvelle un bail sur `chat.presence.*` pour indiquer à Twitch Ingress les
chaînes à copier.

La passerelle sert aussi `/healthz` et `/readyz`. Le WebSocket de l’application
de bureau est désactivé.

## État et dépendances

JetStream conserve les événements audio et les alertes, ainsi que les fichiers
audio, pendant cinq minutes. Une livraison reste en attente jusqu’à son
acquittement par la page. Un événement peut être livré plus d’une fois ; les
pages ignorent donc les identifiants déjà traités. Le chat est transmis en
direct seulement : les messages envoyés pendant la déconnexion d’une source ne
sont pas rejoués.

## Comportement en cas d’échec

Une révocation ferme le flux d’événements. Un extrait absent ou expiré renvoie
une erreur 404. La fermeture d’un flux remet ses événements non acquittés en
livraison. `/readyz` échoue pendant l’arrêt progressif de la passerelle ou
lorsqu’une connexion NATS, un abonnement ou un consommateur requis est
indisponible.

## Code et validation

Voir [app/controls/gateway](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/controls/gateway).
Dans ce répertoire, exécuter `mix deps.get` puis `mix test` avec
`nats-server` disponible dans le PATH.
