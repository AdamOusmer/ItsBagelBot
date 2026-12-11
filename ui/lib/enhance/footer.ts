// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { mountFooterCrew } from '../footer-crew';

export function enhanceFooter(): void {
    let stop: (() => void) | undefined;

    function teardown(): void {
        stop?.();
        stop = undefined;
    }

    function setup(): void {
        stop?.();
        const footer = document.querySelector<HTMLElement>('.bb-footer');
        stop = footer ? mountFooterCrew(footer) : undefined;
    }

    setup();
    document.addEventListener('astro:page-load', setup);
    document.addEventListener('astro:before-swap', teardown);
    window.addEventListener('pagehide', teardown);
}
