// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type Lenis from 'lenis';
import { prefersNativeScroll } from './motion-query';

type LenisWindow = Window & { __lenis?: Lenis };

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

export async function resetSmoothScroll(): Promise<void> {
  (await loadScrollEngine())?.getSmoothScroll()?.scrollTo(0, { immediate: true });
}

export async function syncSmoothScroll(): Promise<void> {
  (await loadScrollEngine())?.getSmoothScroll()?.scrollTo(window.scrollY, { immediate: true });
}

export function onSmoothScroll(fn: (lenis: Lenis) => void): () => void {
  const existing = typeof window === 'undefined' ? undefined : (window as LenisWindow).__lenis;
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
