// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { mountTabGlides } from '../glide';
import { rovingTarget } from '../roving-focus';

const RADIO = 'button[role="radio"]';
const RADIOS = { selector: RADIO, orientation: 'both', wrap: true } as const;

function select(buttons: HTMLButtonElement[], chosen: HTMLButtonElement): void {
    for (const button of buttons) {
        const on = button === chosen;
        button.setAttribute('aria-checked', String(on));
        button.classList.toggle('is-active', on);
        button.tabIndex = on ? 0 : -1;
    }
}

function radios(group: HTMLElement): HTMLButtonElement[] {
    return Array.from(group.querySelectorAll<HTMLButtonElement>(RADIO));
}

function onClick(event: MouseEvent): void {
    const group = event.currentTarget as HTMLElement;
    const chosen = (event.target as Element).closest<HTMLButtonElement>(RADIO);
    if (chosen) select(radios(group), chosen);
}

function onKeydown(event: KeyboardEvent): void {
    const next = rovingTarget(event.currentTarget as HTMLElement, event, RADIOS);
    if (!next) return;
    event.preventDefault();
    next.focus();
    next.click();
}

export function enhanceSegmentedControl(): void {
    const bound = new WeakSet<HTMLElement>();

    function bindSegmented(): void {
        document.querySelectorAll<HTMLElement>('.bb-tabs[role="radiogroup"]').forEach((group) => {
            if (bound.has(group) || radios(group).length === 0) return;
            bound.add(group);
            group.addEventListener('click', onClick);
            group.addEventListener('keydown', onKeydown);
        });
    }

    bindSegmented();
    mountTabGlides();
    document.addEventListener('astro:page-load', () => {
        bindSegmented();
        mountTabGlides();
    });
}
