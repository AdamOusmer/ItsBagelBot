// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import type { CommandView } from './types';
import { parseCounterValue } from './counter-value.ts';

export function usesCount(c: Pick<CommandView, 'uses'>): bigint {
  if (c.uses == null) return 0n;
  const value = parseCounterValue(c.uses);
  if (value === null) throw new RangeError('Invalid command use count');
  return BigInt(value);
}
