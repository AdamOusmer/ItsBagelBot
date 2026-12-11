// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { Automation, RunRecord } from '@bagel/kit/automations';

type Degradable = { degraded?: true };

export type AutomationsPageData = Degradable & { enabled: boolean; automations: Automation[] };

export type AutomationEditorPageData = Degradable & {
  id: string;
  enabled: boolean;
  automation: Automation | null;
  missing: boolean;
  runs: RunRecord[];
  others: { id: string; name: string }[];
};
