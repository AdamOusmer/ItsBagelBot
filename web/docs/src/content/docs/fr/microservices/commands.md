---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Commands
description: "Gère les commandes personnalisées, leurs alias et compteurs, les sources de données externes et leurs clés chiffrées."
docType: reference
---

## Responsabilités

Sesame lit la configuration par projection ou RPC. Gossip résout les définitions et les clés au besoin ; une projection ne doit pas exposer les identifiants déchiffrés. Les modifications alimentent Projector.

## Interfaces

Le préfixe RPC par défaut est `rpc.commands`. Des écritures simultanées peuvent partager une transaction, et chaque appelant attend sa validation : une réponse positive signifie que le changement est enregistré. Le renommage et la suppression utilisent leurs propres transactions. Un consommateur durable traite `data.commands.used` et persiste le reçu du lot avec son incrément avant acquittement. La suppression d’un compte retire ses commandes et identifiants de sources selon la date limite de suppression.

## État et dépendances

Commands possède son schéma ; Projector et Gossip utilisent ses vues et RPC internes.

## Comportement en cas d’échec

Une écriture qui ne peut pas être validée dans le délai prévu renvoie une erreur plutôt qu’une acceptation. Le reçu du compteur et son incrément sont enregistrés ensemble ; un lot livré à nouveau n’est donc pas recompté.

## Code

Source : [app/db/commands/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/db/commands). Voir `main.go`, `rpc/`, `repository/` et `ent/schema/`.

## Validation

Depuis la racine, exécuter `go test ./app/db/commands/...`.
