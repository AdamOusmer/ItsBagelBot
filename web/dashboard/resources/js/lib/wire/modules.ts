// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ModuleDef } from '@bagel/kit';
import type { ModuleStateWire } from '#lib/module-states';

type SharedProps = Record<string, any>;

export type ModulesPageData = SharedProps & {
  modules: ModuleStateWire[];
  degraded?: boolean;
};

export type ModuleEditorPageData = SharedProps & {
  def: ModuleDef;
  locked: boolean;
  voiceAllowed: boolean;
  enabled: boolean;
  config: Record<string, string>;
  revision: number;
  requiresOff: string[];
};
