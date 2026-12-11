// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { mountCursor } from '../cursor-engine';
import { prefersReducedMotion, reduceMotion } from '../motion-query';

function cursorParts(): { dot: HTMLElement; ring: HTMLElement; fill: HTMLElement } | null {
    const dot = document.querySelector<HTMLElement>('.bb-cursor');
    const ring = document.querySelector<HTMLElement>('.bb-cursor-ring');
    const fill = document.querySelector<HTMLElement>('.bb-cursor-fill');
    return dot && ring && fill ? { dot, ring, fill } : null;
}

export function enhanceCursor(): void {
    let dispose: (() => void) | null = null;

    function unmount(): void {
        dispose?.();
        dispose = null;
    }

    function mount(): void {
        if (dispose) return;
        if (prefersReducedMotion()) return;
        const found = cursorParts();
        if (found) dispose = mountCursor(found);
    }

    mount();
    document.addEventListener('astro:page-load', mount);
    document.addEventListener('astro:before-swap', unmount);
    window.addEventListener('pagehide', unmount);
    window.addEventListener('pageshow', mount);
    reduceMotion.addEventListener('change', () => (prefersReducedMotion() ? unmount() : mount()));
}
