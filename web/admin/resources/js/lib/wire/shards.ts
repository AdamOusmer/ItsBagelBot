// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ShardSnapshot } from '@bagel/kit';
import type { TrialSnapshot } from './trials';

export interface FleetRead {
  snapshot: ShardSnapshot;
  degraded: boolean;
}

export interface ShardsProps {
  fleet?: FleetRead;
  trials?: TrialSnapshot | null;
  canViewTrials: boolean;
}
