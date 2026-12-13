// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { Palette } from '@luzir/bolota';

const bolotaPalettes = {
    green: { head: '#62a593', eye: '#111113' },
    gold: { head: '#d8bf91', eye: '#111113' },
    tan: { head: '#eadbbd', eye: '#111113' },
    pale: { head: '#f6efe1', eye: '#111113' },
} satisfies Record<string, Palette>;

export type BolotaTone = keyof typeof bolotaPalettes;

export function bolotaPalette(palette: Palette | BolotaTone | undefined): Palette | undefined {
    return typeof palette === 'string' ? bolotaPalettes[palette] : palette;
}

const BODY_FILL = 0.66;

type Grow = (x: number, y: number) => void;

function growPath(d: string, grow: Grow): void {
    let cmd = 'M', x = 0, y = 0, pending: number[] = [];
    for (const [, letter, num] of d.matchAll(/([A-Za-z])|(-?\d*\.?\d+)/g)) {
        if (letter) {
            cmd = letter;
            pending = [];
        } else if (cmd === 'H') grow((x = +num), y);
        else if (cmd === 'V') grow(x, (y = +num));
        else if (cmd !== 'Z' && pending.push(+num) === 2) {
            grow((x = pending[0]), (y = pending[1]));
            pending = [];
        }
    }
}

export function viewBoxOf(inner: string): string {
    const body = inner.match(/<g[^>]*>(.*?)<\/g>/)?.[1] ?? '';
    let x0 = Infinity, y0 = Infinity, x1 = -Infinity, y1 = -Infinity;
    const grow: Grow = (x, y) => {
        x0 = Math.min(x0, x);
        x1 = Math.max(x1, x);
        y0 = Math.min(y0, y);
        y1 = Math.max(y1, y);
    };
    for (const [, cx, cy, r] of body.matchAll(/<circle cx="([^"]+)" cy="([^"]+)" r="([^"]+)"/g)) {
        grow(+cx - +r, +cy - +r);
        grow(+cx + +r, +cy + +r);
    }
    for (const [, d] of body.matchAll(/<path d="([^"]+)"/g)) growPath(d, grow);
    if (!Number.isFinite(x0)) return '0 0 100 100';
    const side = Math.max(x1 - x0, y1 - y0) / BODY_FILL;
    return `${(x0 + x1 - side) / 2} ${(y0 + y1 - side) / 2} ${side} ${side}`;
}
