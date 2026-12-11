// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { copyText } from '../clipboard';

const FLASH_MS = 1600;

interface CopyPayload {
    text: string;
    announce?: string;
    flashMs?: number;
    legacyFallback?: boolean;
}

function payloadOf(surface: HTMLElement): CopyPayload | null {
    const json = surface.parentElement?.querySelector(':scope > script[type="application/json"]')?.textContent;
    return json ? JSON.parse(json) : null;
}

function flash(surface: HTMLElement, on: boolean, announce?: string): void {
    surface.classList.toggle('is-copied', on);
    const status = surface.parentElement?.querySelector('.bb-copy__status');
    const done = surface.querySelector('.bb-copy__done')?.textContent ?? '';
    if (status) status.textContent = on ? (announce ?? done) : '';
}

export function enhanceCopySurface(): void {
    const timers = new WeakMap<HTMLElement, number>();

    async function copy(surface: HTMLElement, payload: CopyPayload): Promise<void> {
        if (!(await copyText(payload.text, { legacyFallback: Boolean(payload.legacyFallback) }))) return;
        window.clearTimeout(timers.get(surface));
        flash(surface, true, payload.announce);
        const ms = payload.flashMs || FLASH_MS;
        timers.set(surface, window.setTimeout(() => flash(surface, false), ms));
    }

    document.addEventListener('click', (event) => {
        const surface = event.target instanceof Element ? event.target.closest<HTMLElement>('.bb-copy') : null;
        const payload = surface && payloadOf(surface);
        if (surface && payload) void copy(surface, payload);
    });
}
