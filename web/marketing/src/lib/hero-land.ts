// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const LAND_WIDTH = 1600;
export const LAND_HEIGHT = 900;

const STEP = 50;
const MARGIN = 100;

interface Ridge {
    seed: number;
    base: number;
    amp: number;
    period: number;
    detail: number;
    bowl: number;
    lift: number;
    shift: number;
}

type Point = [number, number];

const RIDGES: Ridge[] = [
    { seed: 3, base: 600, amp: 190, period: 640, detail: 0.22, bowl: 0.55, lift: 250, shift: -140 },
    { seed: 7, base: 650, amp: 170, period: 540, detail: 0.2, bowl: 0.5, lift: 210, shift: 180 },
    { seed: 11, base: 705, amp: 130, period: 460, detail: 0.18, bowl: 0.4, lift: 150, shift: -60 },
    { seed: 17, base: 770, amp: 90, period: 420, detail: 0.15, bowl: 0.25, lift: 80, shift: 240 },
    { seed: 23, base: 850, amp: 50, period: 380, detail: 0.12, bowl: 0, lift: 20, shift: 0 },
];

function rng(seed: number): () => number {
    let s = seed >>> 0;
    return () => {
        s = (s + 0x6d2b79f5) >>> 0;
        let t = s;
        t = Math.imul(t ^ (t >>> 15), t | 1);
        t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
        return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
}

function noise1d(seed: number, period: number): (x: number) => number {
    const rand = rng(seed);
    const lattice = Array.from({ length: Math.ceil((LAND_WIDTH + 4 * MARGIN) / period) + 3 }, () => rand());
    return (x) => {
        const p = (x + 2 * MARGIN) / period;
        const i = Math.floor(p);
        const f = p - i;
        const u = f * f * f * (f * (f * 6 - 15) + 10);
        return lattice[i] * (1 - u) + lattice[i + 1] * u;
    };
}

function heightFn(ridge: Ridge): (x: number) => number {
    const broad = noise1d(ridge.seed * 13, ridge.period);
    const fine = noise1d(ridge.seed * 13 + 7, ridge.period / 2.6);
    return (x) => {
        const n = ((1 - ridge.detail) * broad(x) + ridge.detail * fine(x)) ** 1.25;
        const edge = Math.min(1, Math.abs(x - LAND_WIDTH / 2 - ridge.shift) / 900);
        const rise = edge * edge * (3 - 2 * edge);
        return ridge.base - ridge.amp * n * (1 - ridge.bowl * (1 - rise)) - ridge.lift * rise;
    };
}

const heights = RIDGES.map(heightFn);

function samples(layer: number): Point[] {
    const points: Point[] = [];
    for (let x = -MARGIN; x <= LAND_WIDTH + MARGIN; x += STEP) points.push([x, heights[layer](x)]);
    return points;
}

function smooth(points: Point[]): string {
    const at = (i: number) => points[Math.max(0, Math.min(points.length - 1, i))];
    const segments = points.slice(1).map((end, k) => {
        const [p0, p1, p3] = [at(k - 1), at(k), at(k + 2)];
        const c1 = [p1[0] + (end[0] - p0[0]) / 6, p1[1] + (end[1] - p0[1]) / 6];
        const c2 = [end[0] - (p3[0] - p1[0]) / 6, end[1] - (p3[1] - p1[1]) / 6];
        return `C${c1[0].toFixed(1)} ${c1[1].toFixed(1)} ${c2[0].toFixed(1)} ${c2[1].toFixed(1)} ${end[0]} ${end[1].toFixed(1)}`;
    });
    return `M${points[0][0]} ${points[0][1].toFixed(1)}${segments.join('')}`;
}

export const LAND_LAYERS = RIDGES.length;

export function crestPath(layer: number): string {
    return smooth(samples(layer));
}

export function crestAt(layer: number, xPercent: number): number {
    return heights[layer]((xPercent / 100) * LAND_WIDTH);
}
