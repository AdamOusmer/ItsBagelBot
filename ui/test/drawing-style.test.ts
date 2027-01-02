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

function attributeError(key: string, value: string) {
    if (key === 'stroke-width') return /^\$\{pen\.\w+\}$/.test(value) ? null : 'use pen for line weights';
    if (key.startsWith('stroke-line')) return value === 'round' ? null : 'use rounded ends and joins';
    return allowedPaint(value) ? null : `unsupported ${key} ${value}`;
}

function lineErrors(line: string) {
    const errors: string[] = [];
    if (/(?:^|[\s'"`(])#(?:[\da-f]{3,8})\b|\b(?:rgba?|hsla?|oklch)\(/i.test(line)) errors.push('use paint or a brand token');
    for (const [, key, value] of line.matchAll(/\b(fill|stroke|stop-color|stroke-width|stroke-linecap|stroke-linejoin)\s*=\s*["']([^"']*)["']/g)) {
        const error = attributeError(key, value);
        if (error) errors.push(error);
    }
    if (/stroke-width=\{(?!pen\.)/.test(line)) errors.push('use pen for line weights');
    return errors;
}

function violations(source: string) {
    return source.split('\n').flatMap((line, index) =>
        lineErrors(line).map(reason => `line ${index + 1}: ${reason}`));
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
