---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: Admin
description: "Fournit la console du personnel pour les comptes, Ingress, les accès, les notifications et les opérations."
docType: reference
---

## Responsabilités

Admin est un serveur Go qui affiche des pages Svelte 5 au moyen d’Inertia. Ses actions autorisent les opérateurs et appellent les services propriétaires. L’accès réseau et l’autorisation active du personnel sont deux contrôles distincts ; un échec d’autorisation ne doit pas être traité comme une réussite.

## Interfaces

`middleware/staff.go` exige une session sur chaque route non publique, puis vérifie à nouveau le statut actif du personnel auprès du service Users. Un refus met fin à la session. `access/access.go` définit les droits et les rôles appliqués aux actions protégées. Les opérations de tirage et de déploiement appellent leurs propriétaires ; l’indisponibilité d’un service ne prouve pas la réussite.

## État et dépendances

Users et les autres services conservent les données métier. `web/console/` fournit le code serveur partagé avec le tableau de bord ; Kit et UI fournissent le code client partagé.

## Comportement en cas d’échec

L’autorisation est vérifiée à nouveau côté serveur. Une panne du service appelé ne constitue pas une opération réussie.

## Code

Source : [web/admin/](https://github.com/AdamOusmer/ItsBagelBot/tree/main/web/admin). Voir `main.go`, `middleware/staff.go`, `access/`, `actions/`, `handlers/`, `services/` et `resources/js/pages/`.

## Validation

Depuis `web/admin/`, exécuter `go test ./...`, puis `npm ci`, `npm run check`, `npm test` et `npm run build`.
