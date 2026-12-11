// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { GENERATED_MODULES } from './catalog.generated';
import { GIVEAWAY_LIMITS } from './catalog-constants.generated';
import type { ModuleDef } from './module-def';

export { GIVEAWAY_LIMITS } from './catalog-constants.generated';

export const giveawayRuleNumbers = [
  { key: 'min_points', max: GIVEAWAY_LIMITS.maxPoints },
  { key: 'min_watch_seconds', max: GIVEAWAY_LIMITS.maxWatchHours * 3600 },
  { key: 'min_follow_days', max: GIVEAWAY_LIMITS.maxFollowDays },
  { key: 'min_account_days', max: GIVEAWAY_LIMITS.maxAccountDays },
  { key: 'skip_winners_days', max: GIVEAWAY_LIMITS.maxSkipDays },
  { key: 'sub_luck_percent', max: GIVEAWAY_LIMITS.luckMax }
] as const;

export const giveawayRuleToggles = ['exclude_mods', 'followers_only'] as const;

export const GIVEAWAY_MODULE: ModuleDef = GENERATED_MODULES.giveaway;
