// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { field } from '../light-field';

export function enhanceLightField(): void {
    const running = new Set<() => void>();
    const ready = new WeakSet<HTMLElement>();

    function setupField(payload: Element): void {
        const host = payload.previousElementSibling;
        if (!(host instanceof HTMLElement) || ready.has(host)) return;

        const stop = field(host, { warmth: JSON.parse(payload.textContent ?? '{}').warmth || 0.7 });
        if (!stop) return;
        ready.add(host);

        const cleanup = () => {
            stop();
            ready.delete(host);
            running.delete(cleanup);
        };
        running.add(cleanup);
    }

    function setup(): void {
        document.querySelectorAll('.bb-light-field + script[type="application/json"]').forEach(setupField);
    }

    function teardown(): void {
        running.forEach((cleanup) => cleanup());
    }

    setup();
    document.addEventListener('astro:page-load', setup);
    document.addEventListener('astro:before-swap', teardown);
    window.addEventListener('pagehide', teardown);
}
