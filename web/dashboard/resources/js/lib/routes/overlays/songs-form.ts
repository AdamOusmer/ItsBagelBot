// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { songsConfigError, type SongBackground, type SongStyle, type SongsConfig } from '@bagel/kit/overlays';

const field = (fields: FormData, name: keyof SongsConfig | keyof SongBackground | 'expected_rev' | 'id') => String(fields.get(name) ?? '');
const whole = (raw: string) => (/^\d+$/.test(raw) ? Number(raw) : Number.NaN);

export function songsFields(config: SongsConfig): Record<string, string> {
  const fields = { style: config.style, up_next: config.up_next ? '1' : '0' };
  const bg = config.background;
  if (!bg) return fields;
  return { ...fields, color: bg.color, gradient: bg.gradient ?? '', angle: String(bg.angle), opacity: String(bg.opacity) };
}

export function parseSongsSave(fields: FormData) {
  const config: SongsConfig = { style: field(fields, 'style') as SongStyle, up_next: field(fields, 'up_next') === '1' };
  const color = field(fields, 'color');
  const gradient = field(fields, 'gradient');
  const angle = field(fields, 'angle');
  const opacity = field(fields, 'opacity');
  if (color + gradient + angle + opacity) config.background = { color, gradient, angle: whole(angle), opacity: whole(opacity) };
  const error = songsConfigError(config);
  if (error) return { error } as const;
  return { error: null, config, id: whole(field(fields, 'id')) || 0, revision: whole(field(fields, 'expected_rev')) || 0 } as const;
}
