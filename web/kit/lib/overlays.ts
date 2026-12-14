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

export const POWERED_STYLES = ['classic', 'tide', 'flare', 'ink', 'echo'] as const;
export type PoweredStyle = (typeof POWERED_STYLES)[number];

export interface PoweredConfig {
  style?: PoweredStyle;
  every_minutes: number;
  show_seconds: number;
  directions: PoweredDirection[];
  align: PoweredAlign;
}

export type PoweredConfigError = 'overlays.saveInvalid' | 'overlays.invalidEvery' | 'overlays.invalidShow' | 'overlays.invalidFrom' | 'overlays.invalidAlign';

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
  if (!POWERED_STYLES.includes(config.style ?? 'classic')) return 'overlays.saveInvalid';
  if (!inRange(config.every_minutes, MIN_EVERY_MINUTES, MAX_EVERY_MINUTES)) return 'overlays.invalidEvery';
  if (!inRange(config.show_seconds, MIN_SHOW_SECONDS, MAX_SHOW_SECONDS)) return 'overlays.invalidShow';
  if (!validDirections(config.directions)) return 'overlays.invalidFrom';
  if (!(POWERED_ALIGNS as readonly string[]).includes(config.align)) return 'overlays.invalidAlign';
  return null;
}

export function poweredPreviewUrl(config: PoweredConfig, premium: boolean, origin: string = POWERED_ORIGIN): string {
  const query = new URLSearchParams({
    preview: '1',
    style: config.style ?? 'classic',
    show: String(config.show_seconds),
    from: config.directions.join(','),
    align: config.align,
    premium: premium ? '1' : '0'
  });
  return `${origin}/powered?${query}`;
}

export const SONG_STYLES = ['glass', 'strip', 'stripwide', 'deck', 'pulse', 'poster', 'air', 'line', 'halo', 'fluid','gallery', 'headline', 'wave', 'ticker'] as const;
export const DEFAULT_SONG_STYLE: SongStyle = 'glass';

export type SongStyle = (typeof SONG_STYLES)[number];

export const SONG_GRADIENTS = ['linear', 'radial', 'conic', 'random'] as const;
export type SongStop = { color: string; position: number };
export interface SongBackground {
  kind: 'solid' | 'cover' | (typeof SONG_GRADIENTS)[number];
  stops: SongStop[];
  opacity: number;
  angle: number;
  seed: number;
  fade: number;
}

export const HALO_BACKGROUND: SongBackground = {
  kind: 'random', angle: 135, opacity: 100, seed: 34, fade: 54,
  stops: [
    { color: '#15142e', position: 0 },
    { color: '#02676e', position: 12 },
    { color: '#472b82', position: 60 },
    { color: '#852554', position: 100 }
  ]
};

export interface SongsConfig {
  background?: SongBackground;
  progress_color?: string;
  style: SongStyle;
  up_next: boolean;
}

export type SongsConfigError = 'overlays.invalidSongStyle' | 'overlays.saveInvalid';

export function defaultSongsConfig(): SongsConfig {
  return { style: DEFAULT_SONG_STYLE, up_next: true };
}

const songColor = /^#[0-9a-f]{6}$/i;

function validStop(stop: SongStop, index: number, stops: SongStop[]) {
  if (!songColor.test(stop?.color)) return false;
  const previous = stops[index - 1]?.position ?? -1;
  return inRange(stop.position, 0, 100) && stop.position > previous;
}

function validStops(bg: SongBackground) {
  if (!Array.isArray(bg.stops) || !bg.stops.every(validStop)) return false;
  if (bg.kind === 'solid') return bg.stops.length === 1;
  if (bg.kind === 'cover') return bg.stops.length === 0;
  return bg.stops.length >= 2 && SONG_GRADIENTS.includes(bg.kind);
}

export function songsConfigError(config: SongsConfig): SongsConfigError | null {
  if (!(SONG_STYLES as readonly string[]).includes(config.style)) return 'overlays.invalidSongStyle';
  if (config.progress_color !== undefined && !songColor.test(config.progress_color)) return 'overlays.saveInvalid';
  if (config.background && !validBackground(config.background)) return 'overlays.saveInvalid';
  return null;
}

function validBackground(bg: SongBackground) {
  if (!validStops(bg)) return false;
  if (!inRange(bg.fade, 0, 100) || !inRange(bg.seed, 0, 4294967295)) return false;
  return inRange(bg.opacity, 0, 100) && inRange(bg.angle, 0, 360);
}

export function songsPreviewUrl(config: SongsConfig, origin: string = POWERED_ORIGIN): string {
  const query = new URLSearchParams({ preview: 'songqueue', style: config.style, upnext: config.up_next ? '1' : '0' });
  if (config.progress_color) query.set('progress_color', config.progress_color);
  if (config.background) query.set('background', JSON.stringify(config.background));
  return `${origin}/o?${query}`;
}
