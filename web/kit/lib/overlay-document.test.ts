// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { describe, expect, test } from 'bun:test';
import { readdirSync, readFileSync } from 'node:fs';
import {
  ASSET_TYPES, WIDGET_KINDS, allowed, assetLimits, overlayLimits, validateDocument,
  type OverlayErrorCode
} from './overlay-document';

const root = new URL('../../../internal/domain/overlays/testdata/', import.meta.url);
const fixture = (name: string): any => JSON.parse(readFileSync(new URL(name, root), 'utf8'));
const codeOf = (input: unknown) => {
  const result = validateDocument(input);
  return result.ok ? null : result.error.code;
};

const widget = (id: string, kind = 'text', settings: object = {}) => ({
  id, name: 'Widget', kind, x: 0, y: 0, w: 100, h: 100, rotation: 0, opacity: 1, hidden: false, locked: false, settings
});
const customDocument = (over: object = {}) => ({
  version: 2, kind: 'custom', id: 'overlay-1', name: 'Main', width: 1920, height: 1080, rev: 0, ...over
});

describe('overlay document fixtures', () => {
  test.each(['valid/system.json', 'valid/custom.json', 'valid/songqueue.json'])('%s is valid', (name) => {
    expect(codeOf(fixture(name))).toBeNull();
  });

  test.each([
    ['classic', null], ['tide', null], ['flare', null], ['ink', null], ['echo', null], ['deck', 'invalid_config']
  ])('validates the powered style %s', (style, code) => {
    const doc = fixture('valid/system.json');
    expect(codeOf({ ...doc, config: { ...doc.config, style } })).toBe(code);
  });

  test.each([
    ['#F08034', null], ['#abc', 'invalid_config'], ['url(image)', 'invalid_config']
  ])('validates the progress color %s without a custom fill', (progress_color, code) => {
    const songs = { style: 'pulse', up_next: true, progress_color };
    expect(codeOf({ ...fixture('valid/songqueue.json'), songs })).toBe(code);
  });

  test.each([
    ['#2B1347', null],
    ['url(image)', 'invalid_config']
  ])('validates the song gradient color %s', (gradient, code) => {
    const background = {
      kind: 'radial', stops: [{ color: '#254741', position: 0 }, { color: gradient, position: 80 }],
      angle: 135, opacity: 0, seed: 0, fade: 60
    };
    const songs = { style: 'poster', up_next: true, background };
    expect(codeOf({ ...fixture('valid/songqueue.json'), songs })).toBe(code);
  });

  test.each([
    ['a powered document with songs', { ...fixture('valid/system.json'), songs: fixture('valid/songqueue.json').songs }],
    ['a songqueue document with config', { ...fixture('valid/songqueue.json'), config: fixture('valid/system.json').config }],
    ['a songqueue document with an unknown style', { ...fixture('valid/songqueue.json'), songs: { style: 'neon', up_next: true } }],
    ['a songqueue document without songs', { ...fixture('valid/songqueue.json'), songs: undefined }]
  ])('%s is invalid_config', (_name, document) => {
    expect(codeOf(document)).toBe('invalid_config');
  });

  const invalid = readdirSync(new URL('invalid/', root)).filter((name) => name.endsWith('.json'));

  test('invalid fixtures exist', () => {
    expect(invalid.length).toBeGreaterThan(0);
  });

  test.each(invalid)('%s reports its own code', (name) => {
    expect(codeOf(fixture(`invalid/${name}`))).toBe(name.replace(/\.json$/, '') as OverlayErrorCode);
  });
});

describe('overlay document limits', () => {
  const cases: [string, object, OverlayErrorCode][] = [
    ['widget count', customDocument({ widgets: Array.from({ length: overlayLimits.maxWidgets + 1 }, (_, i) => widget(`w${i}`)) }), 'too_many_widgets'],
    ['asset count', customDocument({ assets: Object.fromEntries(Array.from({ length: overlayLimits.overlayAssets + 1 }, (_, i) => [`a${i}`, {}])) }), 'too_many_assets'],
    ['document size', customDocument({ widgets: [widget('w1', 'text', { text: 'a'.repeat(overlayLimits.documentBytes) })] }), 'document_too_large']
  ];

  test.each(cases)('%s', (_name, document, code) => {
    expect(codeOf(document)).toBe(code);
  });
});

const assetWith = (url: string) => ({
  a1: { type: 'png', bytes: 1024, w: 10, h: 10, duration_ms: 0, sha256: 'ab'.repeat(32), url }
});

describe('overlay asset url', () => {
  test.each([
    ['a cdn url', 'https://cdn.itsbagelbot.com/u/1/a1', null],
    ['a missing url', '', 'invalid_asset'],
    ['another host', 'https://example.com/u/1/a1', 'invalid_asset'],
    ['plain http', 'http://cdn.itsbagelbot.com/u/1/a1', 'invalid_asset'],
    ['a lookalike host', 'https://cdn.itsbagelbot.com.example.test/a1', 'invalid_asset']
  ])('%s', (_name, url, code) => {
    expect(codeOf(customDocument({ assets: assetWith(url) }))).toBe(code);
  });
});

describe('premium rule', () => {
  test.each([
    ['system', false, true],
    ['system', true, true],
    ['custom', false, false],
    ['custom', true, true]
  ] as const)('%s premium=%s', (kind, premium, want) => {
    expect(allowed(kind, premium)).toBe(want);
  });
});

describe('pinned limits', () => {
  test('match the table shared with Go', () => {
    const pinned = fixture('limits.json');
    const current = {
      limits: {
        document_bytes: overlayLimits.documentBytes,
        max_widgets: overlayLimits.maxWidgets,
        overlay_asset_bytes: overlayLimits.overlayAssetBytes,
        overlay_assets: overlayLimits.overlayAssets,
        account_bytes: overlayLimits.accountBytes,
        account_overlays: overlayLimits.accountOverlays,
        account_assets: overlayLimits.accountAssets,
        account_uploads_per_hour: overlayLimits.accountUploadsPerHour,
        import_unpacked_bytes: overlayLimits.importUnpackedBytes,
        import_entries: overlayLimits.importEntries,
        import_ratio: overlayLimits.importRatio,
        lapse_retention_days: overlayLimits.lapseRetentionDays
      },
      assets: Object.fromEntries(
        ASSET_TYPES.map((type) => [type, {
          max_bytes: assetLimits[type].maxBytes,
          max_width: assetLimits[type].maxWidth,
          max_height: assetLimits[type].maxHeight,
          max_pixels: assetLimits[type].maxPixels,
          max_duration_ms: assetLimits[type].maxDurationMs,
          max_frames: assetLimits[type].maxFrames,
          max_per_overlay: assetLimits[type].maxPerOverlay
        }])
      ),
      widget_kinds: [...WIDGET_KINDS]
    };
    expect(current).toEqual(pinned);
  });
});
