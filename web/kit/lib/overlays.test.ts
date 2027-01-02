// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import {
  DEFAULT_EVERY_MINUTES, DEFAULT_POWERED_ALIGN, DEFAULT_SHOW_SECONDS, MAX_EVERY_MINUTES, MAX_SHOW_SECONDS,
  MIN_EVERY_MINUTES, MIN_SHOW_SECONDS, POWERED_ALIGNS, POWERED_DIRECTIONS, POWERED_ORIGIN, POWERED_STYLES,
  HALO_BACKGROUND, SONG_GRADIENTS, SONG_STYLES, defaultPoweredConfig, defaultSongsConfig, poweredConfigError, poweredPreviewUrl, songsConfigError,
  songsPreviewUrl, type PoweredConfig, type SongsConfig
} from './overlays';

const source = await Bun.file(new URL('../../../internal/domain/rpc/overlays/overlays.go', import.meta.url)).text();
const shell = await Bun.file(new URL('../../../overlays/shell.html', import.meta.url)).text();
const halo = await Bun.file(new URL('../../../overlays/kinds/songs/styles/halo.js', import.meta.url)).text();

const goInt = (name: string) => Number(source.match(new RegExp(`^\\s*${name}\\s*=\\s*(\\d+)$`, 'm'))?.[1]);
const goValues = (type: string) => [...source.matchAll(new RegExp(`^\\s*\\w+\\s+${type}\\s*=\\s*"([a-z]+)"$`, 'gm'))].map((m) => m[1]);
const shellStyles = (kind: string) =>
  [...shell.matchAll(new RegExp(`<script src="/powered/kinds/${kind}/styles/(\\w+)\\.js`, 'g'))].map((m) => m[1]);

test('powered overlay limits match the Go contract', () => {
  expect({
    MinEveryMinutes: MIN_EVERY_MINUTES,
    MaxEveryMinutes: MAX_EVERY_MINUTES,
    DefaultEveryMinutes: DEFAULT_EVERY_MINUTES,
    MinShowSeconds: MIN_SHOW_SECONDS,
    MaxShowSeconds: MAX_SHOW_SECONDS,
    DefaultShowSeconds: DEFAULT_SHOW_SECONDS,
    Direction: POWERED_DIRECTIONS,
    Align: POWERED_ALIGNS,
    PoweredStyle: POWERED_STYLES,
    PoweredBuilders: POWERED_STYLES,
    DefaultAlign: DEFAULT_POWERED_ALIGN,
    DefaultDirections: defaultPoweredConfig().directions,
    PageURL: `${POWERED_ORIGIN}/powered`
  }).toEqual({
    MinEveryMinutes: goInt('MinEveryMinutes'),
    MaxEveryMinutes: goInt('MaxEveryMinutes'),
    DefaultEveryMinutes: goInt('DefaultEveryMinutes'),
    MinShowSeconds: goInt('MinShowSeconds'),
    MaxShowSeconds: goInt('MaxShowSeconds'),
    DefaultShowSeconds: goInt('DefaultShowSeconds'),
    Direction: goValues('Direction'),
    Align: goValues('Align'),
    PoweredStyle: goValues('PoweredStyle'),
    PoweredBuilders: shellStyles('powered'),
    DefaultAlign: source.match(/Align:\s+Align(\w+),/)?.[1]?.toLowerCase(),
    DefaultDirections: [source.match(/Directions:\s+\[\]Direction\{Direction(\w+)\}/)?.[1]?.toLowerCase()],
    PageURL: source.match(/PoweredURLPrefix = "([^"#]+)#"/)?.[1]
  });
});

const base = defaultPoweredConfig();

test.each([
  { name: 'unknown badge', config: { ...base, style: 'deck' }, error: 'overlays.saveInvalid' },
  { name: 'the default', config: base, error: null },
  { name: 'the shortest wait', config: { ...base, every_minutes: 5 }, error: null },
  { name: 'a wait under the floor', config: { ...base, every_minutes: 4 }, error: 'overlays.invalidEvery' },
  { name: 'a wait over the cap', config: { ...base, every_minutes: 121 }, error: 'overlays.invalidEvery' },
  { name: 'a fractional wait', config: { ...base, every_minutes: 7.5 }, error: 'overlays.invalidEvery' },
  { name: 'the longest show', config: { ...base, show_seconds: 20 }, error: null },
  { name: 'a show under the floor', config: { ...base, show_seconds: 5 }, error: 'overlays.invalidShow' },
  { name: 'no edges', config: { ...base, directions: [] }, error: 'overlays.invalidFrom' },
  { name: 'two edges', config: { ...base, directions: ['top', 'left'] }, error: 'overlays.invalidFrom' },
  { name: 'an unknown edge', config: { ...base, directions: ['middle'] }, error: 'overlays.invalidFrom' },
  { name: 'an unknown position', config: { ...base, align: 'middle' }, error: 'overlays.invalidAlign' }
])('validates $name', ({ config, error }) => {
  expect(poweredConfigError(config as PoweredConfig)).toBe(error as never);
});

test('song overlay styles match the Go contract', () => {
  expect({ Styles: SONG_STYLES, Builders: SONG_STYLES, Default: defaultSongsConfig() }).toEqual({
    Styles: goValues('SongStyle'),
    Builders: shellStyles('songs'),
    Default: { style: source.match(/Style:\s+SongStyle(\w+),/)?.[1]?.toLowerCase(), up_next: true }
  });
});

test('Halo opens with the same editable random gradient in the dashboard and browser source', () => {
  const preset = halo.match(/const HALO_BACKGROUND = (.+);/)?.[1];
  expect(JSON.parse(preset ?? 'null')).toEqual(HALO_BACKGROUND);
  expect(HALO_BACKGROUND.kind).toBe('random');
  expect(songsConfigError({ style: 'halo', up_next: true, background: HALO_BACKGROUND })).toBeNull();
});

const colors = [{ color: '#abcDEF', position: 0 }, { color: '#303050', position: 100 }];
const palette = { stops: colors, angle: 360, opacity: 0, seed: 340, fade: 70 };

test.each([
  ...SONG_GRADIENTS.map(kind => ({
    name: kind, config: { style: 'pulse', up_next: true, background: { ...palette, kind } }, error: null
  })),
  { name: 'cover', config: { style: 'pulse', up_next: true, background: { ...palette, kind: 'cover', stops: [] } }, error: null },
  ...SONG_STYLES.map((style) => ({ name: style, config: { style, up_next: false }, error: null })),
  ...[
    { kind: 'unknown' }, { kind: 'solid' }, { kind: 'cover' }, { stops: [colors[0]] }, { stops: [...colors].reverse() },
    { stops: [{ color: '#abc', position: 0 }, colors[1]] }, { stops: [colors[0], colors[0]] },
    { seed: -1 }, { seed: 4294967296 }, { fade: 101 }, { opacity: -1 }, { opacity: 101 }, { angle: 1.5 }, { angle: 361 }
  ].map((invalid) => ({
    name: JSON.stringify(invalid),
    config: { style: 'poster', up_next: true, background: { ...palette, kind: 'random', ...invalid } },
    error: 'overlays.saveInvalid'
  })),
  { name: 'an unknown style', config: { style: 'neon', up_next: true }, error: 'overlays.invalidSongStyle' }
])('validates $name', ({ config, error }) => {
  expect(songsConfigError(config as SongsConfig)).toBe(error as never);
});

test('the song preview link carries the style and the up next switch', () => {
  const url = new URL(songsPreviewUrl({ style: 'deck', up_next: false }));
  expect([url.origin + url.pathname, Object.fromEntries(url.searchParams)]).toEqual([
    `${POWERED_ORIGIN}/o`, { preview: 'songqueue', style: 'deck', upnext: '0' }
  ]);
  expect(songsPreviewUrl(defaultSongsConfig(), 'http://localhost:1')).toBe('http://localhost:1/o?preview=songqueue&style=glass&upnext=1');
});

test('song previews preserve a transparent gradient', () => {
  const background = { ...palette, kind: 'random' as const };
  const url = new URL(songsPreviewUrl({ style: 'poster', up_next: true, progress_color: '#ffcc55', background }));
  expect(Object.fromEntries(url.searchParams)).toEqual({
    preview: 'songqueue', style: 'poster', upnext: '1', progress_color: '#ffcc55', background: JSON.stringify(background)
  });
});

test('the preview link carries the look and the plan, never a token', () => {
  const url = new URL(poweredPreviewUrl({ ...base, style: 'flare', show_seconds: 12, directions: ['left'], align: 'center' }, true));
  expect([url.origin + url.pathname, Object.fromEntries(url.searchParams), url.hash]).toEqual([
    `${POWERED_ORIGIN}/powered`, { preview: '1', style: 'flare', show: '12', from: 'left', align: 'center', premium: '1' }, ''
  ]);
});
