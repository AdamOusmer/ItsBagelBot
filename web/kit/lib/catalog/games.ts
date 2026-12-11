// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { GENERATED_MODULES } from './catalog.generated';
import type { ModuleDef } from './module-def';

export const GAMBLE_MODULE: ModuleDef = GENERATED_MODULES.gamble;
export const DUEL_MODULE: ModuleDef = GENERATED_MODULES.duel;
export const GAME_MODULE_DEFS: readonly ModuleDef[] = [GAMBLE_MODULE, DUEL_MODULE];
