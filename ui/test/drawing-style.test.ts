// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { paint, pen } from '../drawings/style';

const root = new URL('../drawings/', import.meta.url);
const brand = readFileSync(new URL('../styles/brand.css', import.meta.url), 'utf8');
const tokens = new Set(Array.from(brand.matchAll(/--(bb-[\w-]+):\s*#[\da-f]+;/gi), match => `var(--${match[1]})`));

function allowedPaint(value: string) {
    if (tokens.has(value)) return true;
    return /^(none|currentColor|url\(#[\w.-]+\)|\$\{[\w.]+\})$/.test(value);
}

function violations(source: string) {
    const errors: string[] = [];
    for (const [index, line] of source.split('\n').entries()) {
        const flag = (reason: string) => errors.push(`line ${index + 1}: ${reason}`);
        if (/(?:^|[\s'"`(])#(?:[\da-f]{3,8})\b|\b(?:rgba?|hsla?|oklch)\(/i.test(line)) flag('use paint or a brand token');
        for (const [, key, value] of line.matchAll(/\b(fill|stroke|stop-color|stroke-width|stroke-linecap|stroke-linejoin)\s*=\s*["']([^"']*)["']/g)) {
            if (key === 'stroke-width') {
                if (!/^\$\{pen\.\w+\}$/.test(value)) flag('use pen for line weights');
            } else if (key.startsWith('stroke-line')) {
                if (value !== 'round') flag('use rounded ends and joins');
            } else if (!allowedPaint(value)) flag(`unsupported ${key} ${value}`);
        }
        if (/stroke-width=\{(?!pen\.)/.test(line)) flag('use pen for line weights');
    }
    return errors;
}

test('the palette and line weights are valid', () => {
    for (const color of Object.values(paint)) expect(color).toMatch(/^#[0-9a-f]{6}$/);
    for (const width of Object.values(pen)) expect(width).toBeGreaterThan(0);
});

test('new drawing files follow the shared palette, line weights and rounded strokes', () => {
    const errors: string[] = [];
    for (const file of new Bun.Glob('**/*.{ts,astro,svelte,svg,css}').scanSync(root.pathname)) {
        if (file === 'style.ts') continue;
        const source = readFileSync(new URL(file, root), 'utf8');
        errors.push(...violations(source).map(error => `${file} ${error}`));
    }
    expect(errors).toEqual([]);
});

test('style checks reject independent colors, arbitrary strokes and square caps', () => {
    for (const invalid of ['fill="red"', 'fill="var(--bb-unknown)"', "stroke='#f12345'", 'stroke-width={8}', 'stroke-width="3"', 'stroke-linecap="butt"', 'stroke-linejoin="miter"']) {
        expect(violations(`<path ${invalid}/>`)).not.toBeEmpty();
    }
});
