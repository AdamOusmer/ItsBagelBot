// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { Bastion, McsrSettings, SavedMcsrSettings } from '#lib/wire/overlays';

export const layouts = ['detailed', 'compact', 'minimal', 'bastion'] as const;
export const bastions: Bastion[] = ['bridge', 'treasure', 'housing', 'stables'];

export function mcsrConfig(settings: SavedMcsrSettings = {}, layout = settings.layout ?? 'detailed') {
  const { font = 'minecraft', tint = false, background } = settings;
  const legacy = bastions.find(name => name === layout);
  const style = legacy ? 'bastion' : layouts.find(name => name === layout) ?? 'detailed';
  const selected = [...new Set(settings.bastions?.filter(name => bastions.includes(name)))];
  const models = selected.length ? selected : [legacy ?? 'bridge'];
  const config: McsrSettings = { layout: style, font, tint, background: tint ? undefined : background };
  if (style === 'bastion') config.bastions = models;
  return { kind: 'mcsr' as const, style, settings: config };
}
