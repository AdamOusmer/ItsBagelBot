// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { McsrSettings } from '#lib/wire/overlays';

export const layouts = ['detailed', 'compact', 'minimal'] as const;

export function mcsrConfig(settings?: Partial<McsrSettings>, style: McsrSettings['layout'] = settings?.layout ?? 'detailed') {
  const { font = 'minecraft', tint = false, background } = settings ?? {};
  return { kind: 'mcsr' as const, style, settings: { layout: style, font, tint, background: tint ? undefined : background } };
}
