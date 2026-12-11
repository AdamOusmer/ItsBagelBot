// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { mountReadingProgress } from '../reading-progress';

export function enhanceReadingProgress(): void {
    let dispose: (() => void) | null = null;

    function teardown(): void {
        dispose?.();
        dispose = null;
    }

    function setup(): void {
        teardown();
        const fill = document.querySelector<HTMLElement>('.bb-reading-progress__fill');
        if (fill) dispose = mountReadingProgress(fill);
    }

    setup();
    document.addEventListener('astro:page-load', setup);
    document.addEventListener('astro:before-swap', teardown);
    window.addEventListener('pagehide', teardown);
}
