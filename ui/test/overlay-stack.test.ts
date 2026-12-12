// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { hasOpenOverlay, isTopmost, overlayZIndex, pushOverlay, removeOverlay } from '../lib/overlay-stack';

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
  expect(hasOpenOverlay()).toBe(false);
});
