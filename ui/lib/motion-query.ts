// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type MotionQuery = {
    readonly matches: boolean;
    addEventListener(type: 'change', listener: () => void): void;
    removeEventListener(type: 'change', listener: () => void): void;
};

const ABSENT: MotionQuery = {
    matches: false,
    addEventListener() {},
    removeEventListener() {},
};

export function mediaQuery(feature: string): MotionQuery {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return ABSENT;
    return window.matchMedia(feature);
}

export const reduceMotion: MotionQuery = /* @__PURE__ */ mediaQuery('(prefers-reduced-motion: reduce)');

const touchOnly = /* @__PURE__ */ mediaQuery('(hover: none) and (pointer: coarse)');

export const finePointer: MotionQuery = /* @__PURE__ */ mediaQuery('(hover: hover) and (pointer: fine)');

export function prefersReducedMotion(): boolean {
    return reduceMotion.matches;
}

export function prefersNativeScroll(): boolean {
    return prefersReducedMotion() || touchOnly.matches;
}

export function hasFinePointer(): boolean {
    return finePointer.matches;
}
