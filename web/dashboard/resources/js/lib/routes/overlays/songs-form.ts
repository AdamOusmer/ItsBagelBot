// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { songsConfigError, type SongStyle, type SongsConfig } from '@bagel/kit/overlays';

const field = (fields: FormData, name: keyof SongsConfig | 'expected_rev' | 'id') => String(fields.get(name) ?? '');
const whole = (raw: string) => (/^\d+$/.test(raw) ? Number(raw) : Number.NaN);

export function songsFields(config: SongsConfig): Record<string, string> {
  const fields = { style: config.style, up_next: config.up_next ? '1' : '0' };
  return config.background ? { ...fields, background: JSON.stringify(config.background) } : fields;
}

export function parseSongsSave(fields: FormData) {
  const config: SongsConfig = { style: field(fields, 'style') as SongStyle, up_next: field(fields, 'up_next') === '1' };
  const background = field(fields, 'background');
  if (background) {
    try { config.background = JSON.parse(background); }
    catch { return { error: 'overlays.saveInvalid' } as const; }
  }
  const error = songsConfigError(config);
  if (error) return { error } as const;
  return { error: null, config, id: whole(field(fields, 'id')) || 0, revision: whole(field(fields, 'expected_rev')) || 0 } as const;
}
