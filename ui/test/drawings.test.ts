// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { experimental_AstroContainer } from 'astro/container';
import { render } from 'svelte/server';
import AstroDrawing from '../drawings/Drawing.astro';
import Drawing from '../drawings/Drawing.svelte';
import StreamScene from '../drawings/StreamScene.svelte';
import { panoramas } from '../drawings/panoramas';
import { planScene } from '../drawings/plans';
import { stream } from '../drawings/stream';
import { scenery } from '../drawings/scenery';
import { lakeside, hideaway } from '../drawings/scenes';
import { normalise } from './normalise';

const custom = { viewBox: '0 0 17 40', inner: '<circle cx="7" cy="8" r="5" fill="currentColor"/>' };

function geometry(html: string) {
    return normalise(html).replace(/(?:id="|url\(#)[\w.-]+/g, 'ref');
}

test('Astro and Svelte accept the same drawings including a custom shape without a mascot', async () => {
    const container = await experimental_AstroContainer.create();
    const layers = Object.values(stream).map(scene => scene.back);
    for (const art of [custom, lakeside, hideaway, ...Object.values(panoramas), ...Object.values(planScene), ...layers, stream.gift.front]) {
        const props = { art, class: 'sample' };
        const astro = await container.renderToString(AstroDrawing, { props });
        const svelte = render(Drawing, { props }).body;
        expect(geometry(astro)).toBe(geometry(svelte));
        expect(geometry(astro)).toContain(geometry(art.inner));
    }
});

test('each instance resolves its own gradients when repeated', async () => {
    const container = await experimental_AstroContainer.create();
    const props = { art: planScene.free };
    const copies = await Promise.all([1, 2].map(() => container.renderToString(AstroDrawing, { props })));
    const seen = new Set<string>();
    for (const html of copies) {
        const ids = Array.from(html.matchAll(/id="([^"]+)"/g), match => match[1]);
        expect(ids.length).toBeGreaterThan(0);
        for (const id of ids) {
            expect(seen.has(id)).toBe(false);
            expect(html).toContain(`url(#${id})`);
            seen.add(id);
        }
    }
});

test('stream art supports multiple actors and a foreground above the mascot', () => {
    const queue = render(StreamScene, { props: { art: stream.queue } }).body;
    const gift = render(StreamScene, { props: { art: stream.gift } }).body;
    expect(queue.match(/role="img"/g)).toHaveLength(3);
    expect(gift.indexOf('role="img"')).toBeGreaterThan(gift.indexOf('linearGradient'));
    expect(gift.indexOf('M25 51H75')).toBeGreaterThan(gift.indexOf('role="img"'));
});

test('scenery composes drawings in depth order and preserves their proportions', () => {
    const art = scenery({
        width: 320, height: 180,
        background: [{ art: custom, x: 0, y: 0, width: 34 }],
        subjects: [{ art: stream.gift.front, x: 20, y: 30, width: 50, rotate: 6 }],
        foreground: [{ art: stream.keys.back, x: 40, y: 60, width: 50 }],
    });
    expect(art.viewBox).toBe('0 0 320 180');
    expect(art.inner).toContain('width="34" height="80"');
    expect(art.inner).toMatch(/currentColor[\s\S]+rotate\(6 25 25\)[\s\S]+thread/);
});

test('placing the same landscape twice keeps both gradients independent', () => {
    const placement = { art: lakeside, x: 0, y: 0, width: 100 };
    const art = scenery({ width: 200, height: 60, subjects: [placement, { ...placement, x: 100 }] });
    const html = render(Drawing, { props: { art } }).body;
    const ids = Array.from(html.matchAll(/id="([^"]+)"/g), match => match[1]);
    expect(new Set(ids).size).toBe(4);
    for (const id of ids) expect(html).toContain(`url(#${id})`);
});

test('scenery rejects invalid dimensions, malformed view boxes and non-finite positions', () => {
    const placement = { art: custom, x: 0, y: 0, width: 10 };
    for (const patch of [{ width: 0 }, { height: -1 }, { x: Infinity }, { opacity: 2 }, { art: { ...custom, viewBox: 'invalid' } }]) {
        expect(() => scenery({ width: 100, height: 60, subjects: [{ ...placement, ...patch }] })).toThrow(RangeError);
    }
});
