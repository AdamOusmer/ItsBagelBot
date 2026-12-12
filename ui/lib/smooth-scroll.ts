// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type Lenis from 'lenis';
import { prefersNativeScroll } from './motion-query';
import { getSmoothScroll } from './scroll-state';

const waiting = new Set<(lenis: Lenis) => void>();

export async function loadScrollEngine() {
  if (typeof window === 'undefined' || prefersNativeScroll()) return null;
  return import('./lenis').catch(() => null);
}

export async function initLenis(): Promise<() => void> {
  const smooth = (await loadScrollEngine())?.createSmoothScroll();
  if (smooth) for (const fn of [...waiting]) fn(smooth.lenis);
  return smooth?.destroy ?? (() => {});
}

export function syncSmoothScroll(top: number): void {
  getSmoothScroll()?.scrollTo(top, { immediate: true });
}

export function onSmoothScroll(fn: (lenis: Lenis) => void): () => void {
  const existing = getSmoothScroll();
  if (existing) {
    fn(existing);
    return () => {};
  }
  const once = (lenis: Lenis) => {
    waiting.delete(once);
    fn(lenis);
  };
  waiting.add(once);
  return () => void waiting.delete(once);
}
