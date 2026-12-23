// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ModuleDef } from './module-def';
import { GENERATED_MODULES } from './catalog.generated';

export { MOD, FREEZE_MAX_MINUTES, GIVEAWAY_LIMITS } from './catalog-constants.generated';
export { namespaceReplyTemplate } from './template-namespaces';
export {
  DISABLED_TRIGGERS_KEY,
  normalizeTrigger,
  commandHeadTrigger,
  commandReplies,
  parseDisabledTriggers,
  formatDisabledTriggers,
  toggleTriggersInList,
  moduleCommandTriggerMap,
  moduleAllowedTriggers
} from './module-triggers';
export { giveawayRuleNumbers, giveawayRuleToggles } from './giveaway';

export const MODULE_CATALOG: readonly ModuleDef[] = Object.values(GENERATED_MODULES);

export function moduleDef(id: string): ModuleDef | undefined {
  return MODULE_CATALOG.find((m) => m.id === id);
}

export function catalogChildren(parentId: string): ModuleDef[] {
  return MODULE_CATALOG.filter((def) => def.parent === parentId);
}

export function catalogIndexable(def: ModuleDef): boolean {
  return !def.hidden && !def.parent && !def.section;
}
