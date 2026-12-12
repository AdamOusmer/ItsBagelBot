// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type Lenis from 'lenis';

export type LenisWindow = Window & { __lenis?: Lenis };

export function getSmoothScroll(): Lenis | undefined {
  return typeof window === 'undefined' ? undefined : (window as LenisWindow).__lenis;
}
