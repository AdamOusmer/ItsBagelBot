// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const MIN_EVERY_MINUTES = 5;
export const MAX_EVERY_MINUTES = 120;
export const DEFAULT_EVERY_MINUTES = 15;
export const MIN_SHOW_SECONDS = 6;
export const MAX_SHOW_SECONDS = 20;
export const DEFAULT_SHOW_SECONDS = 8;

export const POWERED_DIRECTIONS = ['top', 'bottom', 'left', 'right'] as const;
export const POWERED_ALIGNS = ['start', 'center', 'end'] as const;
export const DEFAULT_POWERED_ALIGN: PoweredAlign = 'end';

export const POWERED_ORIGIN = 'https://overlay.itsbagelbot.com';

export type PoweredDirection = (typeof POWERED_DIRECTIONS)[number];
export type PoweredAlign = (typeof POWERED_ALIGNS)[number];

export interface PoweredConfig {
  every_minutes: number;
  show_seconds: number;
  directions: PoweredDirection[];
  align: PoweredAlign;
}

export type PoweredConfigError = 'overlays.invalidEvery' | 'overlays.invalidShow' | 'overlays.invalidFrom' | 'overlays.invalidAlign';

export function defaultPoweredConfig(): PoweredConfig {
  return {
    every_minutes: DEFAULT_EVERY_MINUTES,
    show_seconds: DEFAULT_SHOW_SECONDS,
    directions: ['right'],
    align: DEFAULT_POWERED_ALIGN
  };
}

const inRange = (value: number, min: number, max: number) => Number.isInteger(value) && Math.min(Math.max(value, min), max) === value;

function validDirections(list: readonly string[]): boolean {
  return list.length === 1 && (POWERED_DIRECTIONS as readonly string[]).includes(list[0]!);
}

export function poweredConfigError(config: PoweredConfig): PoweredConfigError | null {
  if (!inRange(config.every_minutes, MIN_EVERY_MINUTES, MAX_EVERY_MINUTES)) return 'overlays.invalidEvery';
  if (!inRange(config.show_seconds, MIN_SHOW_SECONDS, MAX_SHOW_SECONDS)) return 'overlays.invalidShow';
  if (!validDirections(config.directions)) return 'overlays.invalidFrom';
  if (!(POWERED_ALIGNS as readonly string[]).includes(config.align)) return 'overlays.invalidAlign';
  return null;
}

export function poweredPreviewUrl(config: PoweredConfig, premium: boolean, origin: string = POWERED_ORIGIN): string {
  const query = new URLSearchParams({
    preview: '1',
    show: String(config.show_seconds),
    from: config.directions.join(','),
    align: config.align,
    premium: premium ? '1' : '0'
  });
  return `${origin}/powered?${query}`;
}

export const SONG_STYLES = ['glass', 'strip', 'deck', 'pulse', 'poster'] as const;
export const DEFAULT_SONG_STYLE: SongStyle = 'glass';

export type SongStyle = (typeof SONG_STYLES)[number];

export interface SongBackground {
  color: string;
  gradient?: string;
  opacity: number;
  angle: number;
}

export interface SongsConfig {
  background?: SongBackground;
  style: SongStyle;
  up_next: boolean;
}

export type SongsConfigError = 'overlays.invalidSongStyle' | 'overlays.saveInvalid';

export function defaultSongsConfig(): SongsConfig {
  return { style: DEFAULT_SONG_STYLE, up_next: true };
}

export function songsConfigError(config: SongsConfig): SongsConfigError | null {
  if (!(SONG_STYLES as readonly string[]).includes(config.style)) return 'overlays.invalidSongStyle';
  const bg = config.background;
  if (!bg) return null;
  const hex = /^#[0-9a-f]{6}$/i;
  if (!hex.test(bg.color)) return 'overlays.saveInvalid';
  if (bg.gradient && !hex.test(bg.gradient)) return 'overlays.saveInvalid';
  return inRange(bg.opacity, 0, 100) && inRange(bg.angle, 0, 360) ? null : 'overlays.saveInvalid';
}

export function songsPreviewUrl(config: SongsConfig, origin: string = POWERED_ORIGIN): string {
  const query = new URLSearchParams({ preview: 'songqueue', style: config.style, upnext: config.up_next ? '1' : '0' });
  const bg = config.background;
  if (bg) {
    query.set('color', bg.color);
    if (bg.gradient) query.set('gradient', bg.gradient);
    query.set('opacity', String(bg.opacity));
    query.set('angle', String(bg.angle));
  }
  return `${origin}/o?${query}`;
}
