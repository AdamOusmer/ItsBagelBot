---
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
title: AutoMod
description: Transmission facultative des messages du chat admis par Ingress au service externe de modération.
docType: reference
---

## Responsabilités

Pour les essais, Ingress peut transmettre une copie des messages admis à un service externe. Sesame ne contient plus le moteur de modération historique. Cette transmission ne confirme aucune sanction.

## Contrat et échecs

Lorsque le sujet est configuré, `TrialAdmission` appelle `AutomodTrialLane`. Avant le regroupement, `Pipeline.trial_chat_input/3` crée un événement `chat_input` par message valide et le répartit par chaîne. Une entrée invalide ou trop longue ne produit aucune copie.

En cas de surcharge ou d’échec de publication, la file incrémente `Trial/AutomodLaneDropped`. La diffusion ordinaire du chat n’attend aucune décision de modération.

## Sources et validation

Voir [le code d’Ingress](https://github.com/AdamOusmer/ItsBagelBot/tree/main/app/twitch/ingress/lib/ingress), notamment `trial_admission.ex`, `automod_trial_lane.ex` et `pipeline.ex`. Depuis `app/twitch/ingress`, exécutez `mix test test/automod_trial_lane_test.exs test/trial_chat_input_test.exs` pour vérifier la transmission.
