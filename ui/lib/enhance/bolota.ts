// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { parts, type Palette } from '@luzir/bolota';
import type { EngineHandle } from '@luzir/bolota/engine';
import { viewBoxOf } from '../bolota-box';
import { prefersReducedMotion } from '../motion-query';

const PALETTES: Record<string, Palette> = {
    green: { head: '#62a593', eye: '#111113' },
    tan: { head: '#eadbbd', eye: '#111113' },
    pale: { head: '#f6efe1', eye: '#111113' },
};

const POOL = ['wander', 'attentive', 'surprised', 'excited', 'curious', 'confused', 'unimpressed'];
const CYCLE_MS = 2600;
const DEFAULT_SIZE = 30;

type Live = { name: string; handle: EngineHandle | null; timer: number; watcher: IntersectionObserver | null; run: number };

const live = new WeakMap<SVGSVGElement, Live>();

let engine: Promise<typeof import('@luzir/bolota/engine')> | null = null;
const loadEngine = () =>
    (engine ??= Promise.all([
        import('@luzir/bolota/motion.css'),
        import('@luzir/bolota/gaze.css'),
        import('@luzir/bolota/engine'),
    ]).then(([, , loaded]) => loaded));

function hash(text: string): number {
    let h = 5381;
    for (let i = 0; i < text.length; i++) h = ((h << 5) + h + text.charCodeAt(i)) | 0;
    return Math.abs(h);
}

function sizeOf(svg: SVGSVGElement): number {
    return Number(svg.getAttribute('width')) || DEFAULT_SIZE;
}

function paletteOf(svg: SVGSVGElement): Palette | undefined {
    return PALETTES[svg.dataset.palette ?? ''];
}

function paint(svg: SVGSVGElement, name: string): void {
    const pose = parts(name, {
        size: sizeOf(svg),
        palette: paletteOf(svg),
        background: false,
        title: svg.getAttribute('aria-label') || name,
    });
    svg.dataset.bolotaBase ??= svg.getAttribute('class') ?? 'bolota';
    svg.setAttribute('class', [svg.dataset.bolotaBase, pose.cls].filter(Boolean).join(' '));
    svg.setAttribute('viewBox', viewBoxOf(pose.inner));
    if (pose.vars) svg.setAttribute('style', Object.entries(pose.vars).map(([k, v]) => `${k}:${v}`).join(';'));
    else svg.removeAttribute('style');
    svg.innerHTML = pose.inner;
}

function release(svg: SVGSVGElement): void {
    const state = live.get(svg);
    if (!state) return;
    state.run++;
    window.clearInterval(state.timer);
    state.watcher?.disconnect();
    state.handle?.destroy();
    live.delete(svg);
}

function startCycle(svg: SVGSVGElement, state: Live, handle: EngineHandle): void {
    if (svg.dataset.cycle === 'off' || svg.dataset.expression) return;
    let step = 0;
    const offset = hash(state.name) % POOL.length;
    const tick = () => handle.setExpression(POOL[(offset + step++) % POOL.length]);
    tick();
    state.timer = window.setInterval(tick, CYCLE_MS);
}

async function runEngine(svg: SVGSVGElement, state: Live): Promise<void> {
    const run = state.run;
    const { mountEngine } = await loadEngine();
    if (state.run !== run || !svg.isConnected) return;
    const handle = mountEngine(svg, state.name, { size: sizeOf(svg), palette: paletteOf(svg), background: false });
    state.handle = handle;
    handle.loop(svg.dataset.motion ?? 'wander');
    if (svg.dataset.follow !== undefined) handle.follow('window');
    if (svg.dataset.expression) handle.setExpression(svg.dataset.expression);
    else startCycle(svg, state, handle);
}

function whenSeen(svg: SVGSVGElement, state: Live, start: () => void): void {
    if (svg.dataset.gate === undefined || typeof IntersectionObserver !== 'function') return start();
    state.watcher = new IntersectionObserver((entries) => {
        if (!entries.some((entry) => entry.isIntersecting)) return;
        state.watcher?.disconnect();
        state.watcher = null;
        start();
    });
    state.watcher.observe(svg);
}

function animate(svg: SVGSVGElement, state: Live): void {
    if (svg.dataset.active === undefined || prefersReducedMotion()) return;
    whenSeen(svg, state, () => void runEngine(svg, state));
}

function fill(svg: SVGSVGElement): void {
    const name = svg.dataset.bolota;
    if (!name || live.get(svg)?.name === name) return;
    release(svg);
    paint(svg, name);
    const state: Live = { name, handle: null, timer: 0, watcher: null, run: 0 };
    live.set(svg, state);
    animate(svg, state);
}

export function fillBolotas(root: ParentNode = document): void {
    root.querySelectorAll<SVGSVGElement>('svg[data-bolota]').forEach(fill);
}
