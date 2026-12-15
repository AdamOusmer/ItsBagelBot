---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Dashboard
description: "Fournit l’intégration des chaînes, leur configuration, la gestion du compte et les pages publiques."
docType: reference
---

## Responsabilités

Le tableau de bord est un serveur Go qui affiche des pages Svelte 5 au moyen d’Inertia. Ses handlers appellent les services propriétaires par RPC. Les délégués accèdent aux sections autorisées et le personnel peut consulter un tableau de bord avec view-as. Le tableau de bord n’exécute pas les commandes du bot.

## Interfaces

Les routes sont enregistrées dans `routes/web.go`, avec un package par ressource sous `handlers/`. `middleware/guard.go` vérifie le compte et la délégation, et limite un délégué aux sections qui lui ont été accordées. Les actions de modules, commandes, compteurs et overlays valident les données et appellent leurs propriétaires.

L’accueil reprend la scène du Studio et propose des raccourcis vers les éditeurs. Le Studio ouvre la Chatbox sur `/overlays/widget`, la file musicale sur `/overlays/songqueue` et Powered by Bagel sur `/overlays/powered`. Les deux derniers éditeurs ne reprennent un brouillon que si l’identifiant et la révision de l’overlay correspondent.

## État et dépendances

Les services de données possèdent les comptes et la configuration. `web/console/` fournit le code de session, de RPC, d’OAuth et de formulaires partagé avec Admin. Kit fournit les catalogues et fonctions client partagés ; UI fournit les composants de présentation.

## Comportement en cas d’échec

Un compte absent, banni ou révoqué perd sa session avant l’exécution d’une route protégée. Un délégué dont l’autorisation a été retirée quitte le tableau de bord concerné. Une écriture préparée pour un autre tableau de bord renvoie un conflit sans modifier celui en cours.

## Code

Source : [web/dashboard/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/web/dashboard). Voir `main.go`, `bootstrap/`, `routes/web.go`, `middleware/`, `handlers/`, `services/` et `resources/js/pages/`. Le code serveur partagé est dans [web/console/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/web/console) et les définitions partagées sont dans `web/kit/`.

## Validation

Depuis `web/dashboard/`, exécuter `go test ./...`, puis `npm ci`, `npm run check`, `npm test` et `npm run build`. Les tests de session et de fonctionnalités sont ignorés si `VALKEY_TEST_ADDR` ne désigne pas une instance Valkey. Le [README du tableau de bord](https://github.com/AdamOusmer/ItsBagelBot/blob/main/web/dashboard/README.md) décrit l’installation locale.
