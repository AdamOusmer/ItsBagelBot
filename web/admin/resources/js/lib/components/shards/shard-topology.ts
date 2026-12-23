// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { TrialSocket } from '@bagel/kit';
import type { TrialChannel } from '#lib/wire/trials';

type TrialSocketGroup = { slot: number; socket?: TrialSocket; channels: number };

export function activeTrial(row: TrialChannel): boolean {
  return row.state !== 'removed' && row.state !== 'promoted';
}

export function trialSocketGroups(sockets: readonly TrialSocket[] = [], trials: readonly TrialChannel[] = []): TrialSocketGroup[] {
  const groups = new Map<number, TrialSocketGroup>(sockets.map((socket) => [socket.slot, { slot: socket.slot, socket, channels: 0 }]));

  for (const channel of trials.filter(activeTrial)) {
    const slot = channel.slot ?? 0;
    const group = groups.get(slot) ?? { slot, channels: 0 };
    group.channels += 1;
    groups.set(slot, group);
  }

  return [...groups.values()]
    .filter((group) => group.channels > 0 || (group.socket?.channels ?? 0) > 0)
    .sort((a, b) => a.slot - b.slot);
}
