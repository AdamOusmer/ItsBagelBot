// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { claimEscape, isTopmost, overlayZIndex, pushOverlay, removeOverlay } from '../lib/overlay-stack';

test('the latest overlay stays above its parent when an earlier sheet closes', () => {
  const sheet = pushOverlay();
  const dialog = pushOverlay();
  const dialogLayer = overlayZIndex(dialog);
  expect(dialogLayer).toBeGreaterThan(overlayZIndex(sheet));
  removeOverlay(sheet);
  const picker = pushOverlay();
  expect(overlayZIndex(picker)).toBeGreaterThan(dialogLayer);
  expect(isTopmost(picker)).toBe(true);
  removeOverlay(picker);
  expect(isTopmost(dialog)).toBe(true);
  removeOverlay(dialog);
  expect(isTopmost(dialog)).toBe(false);
});

test('an editor only owns the keyboard with no dialog above it', () => {
  const dialog = pushOverlay();
  expect(isTopmost()).toBe(false);
  removeOverlay(dialog);
  expect(isTopmost()).toBe(true);
});

test.each([true, false])('one Escape closes only the dialog over the inspector (sheet %s)', (sheet) => {
  const parent = sheet ? pushOverlay() : undefined;
  const dialog = pushOverlay();
  const escape = () => Object.assign(new Event('keydown', { cancelable: true }), { key: 'Escape' }) as KeyboardEvent;
  const key = escape();
  expect(claimEscape(key, parent)).toBe(false);
  expect(claimEscape(key, dialog)).toBe(true);
  removeOverlay(dialog);
  expect(claimEscape(key, parent)).toBe(false);
  expect(claimEscape(escape(), parent)).toBe(true);
  if (parent !== undefined) removeOverlay(parent);
});
