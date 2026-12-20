// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { UiTopbarContext } from './nav-types';

export function topbarClasses(options: {
  showBrand?: boolean;
  context?: UiTopbarContext;
  className?: string;
}): string {
  const { showBrand = true, context, className = '' } = options;
  return [
    'bb-topbar',
    !showBrand && 'bb-topbar--brandless',
    context && 'bb-topbar--ctx',
    (context?.sharedLabel || context?.actingLabel) && 'bb-topbar--session',
    context && `bb-topbar--ctx-${context.tone}`,
    className || null,
  ]
    .filter(Boolean)
    .join(' ');
}
