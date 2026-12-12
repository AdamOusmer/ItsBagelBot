// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { createDiscardGuard, type DiscardGuard } from '@bagel/ui/svelte/discard-guard';
import { beforeNavigate } from './navigation';

type EditOptions = {
  onDiscard?: () => void;
  onLeave?: () => void;
  keepQueryChanges?: boolean;
};

function keepsEditor(current: URL | undefined, next: URL, keepQuery: boolean): boolean {
  if (current?.href === next.href) return true;
  return keepQuery && current?.pathname === next.pathname;
}

export function guardEdits(dirty: () => boolean, options: EditOptions = {}): DiscardGuard {
  const discard = createDiscardGuard(dirty, options.onDiscard);
  beforeNavigate(({ cancel, resume, willUnload, from, to, type }) => {
    if (!dirty()) return;
    const keepQuery = type === 'goto' || options.keepQueryChanges === true;
    if (to && keepsEditor(from?.url, to.url, keepQuery)) return;
    cancel();
    if (willUnload) return;
    discard.guard(() => {
      options.onLeave?.();
      resume();
    });
  });
  return discard;
}
