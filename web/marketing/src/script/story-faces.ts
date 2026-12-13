// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { reduceMotion } from '@bagel/ui/lib/motion-query';
import { mountEngine, type EngineHandle } from '@luzir/bolota/engine';
import { bolotaProps } from '../lib/bolota-props';
import '@luzir/bolota/motion.css';

const moods = ['attentive', 'curious', 'happy'];

type Face = {
    handle: EngineHandle;
    mood: string;
    wide: boolean;
};

const faces = new Map<SVGSVGElement, Face>();
let observer: IntersectionObserver | undefined;
let timer: number | undefined;
let previous: Face | undefined;
let heroVisible = false;

function pick<T>(choices: T[]) {
    return choices[Math.floor(Math.random() * choices.length)];
}

function show(svg: SVGSVGElement) {
    if (faces.has(svg)) return;
    const { name, size, palette, expression, follow } = bolotaProps(svg);
    const mood = expression ?? 'curious';
    const handle = mountEngine(svg, name, { size, palette, expression: mood, background: false });
    handle.loop(mood === 'sleepy' ? 'idle' : 'wander');
    if (follow) handle.follow('window');
    faces.set(svg, { handle, mood, wide: false });
}

function hide(svg: SVGSVGElement) {
    const face = faces.get(svg);
    if (face === previous) previous = undefined;
    face?.handle.destroy();
    faces.delete(svg);
}

function react() {
    timer = undefined;
    const awake = [...faces.values()].filter(face => face.mood !== 'sleepy');
    if (!awake.length) return;
    const face = pick(awake.length > 1 ? awake.filter(actor => actor !== previous) : awake);
    previous = face;
    face.mood = pick(moods.filter(mood => mood !== face.mood));
    face.handle.setExpression(face.mood);
    face.wide = !face.wide && Math.random() < .3;
    if (face.wide) face.handle.play('wide', { hold: .1, rest: 'wander' });
    schedule();
}

function schedule() {
    if (timer !== undefined || !faces.size) return;
    const delay = heroVisible ? 3700 + Math.random() * 1800 : 2400 + Math.random() * 1400;
    timer = window.setTimeout(react, delay);
}

function update(entries: IntersectionObserverEntry[], source: IntersectionObserver) {
    if (source !== observer) return;
    for (const { target, isIntersecting } of entries) {
        const setVisible = isIntersecting ? show : hide;
        if (target instanceof SVGSVGElement) {
            setVisible(target);
            continue;
        }
        heroVisible = isIntersecting;
        target.classList.toggle('paused', !isIntersecting);
        target.querySelectorAll<SVGSVGElement>('.mascot').forEach(setVisible);
    }
    schedule();
}

function stop() {
    observer?.disconnect();
    observer = undefined;
    heroVisible = false;
    window.clearTimeout(timer);
    timer = undefined;
    for (const svg of faces.keys()) hide(svg);
}

function start() {
    if (document.hidden || reduceMotion.matches) return stop();
    if (observer) return;
    const actors = document.querySelectorAll('.hero .starfield, :is(.stories, .pricing-stage) .live-bolota');
    if (!actors.length) return;
    observer = new IntersectionObserver(update);
    for (const target of actors) observer.observe(target);
}

reduceMotion.addEventListener('change', start);
document.addEventListener('visibilitychange', start);
document.addEventListener('astro:before-swap', stop);
document.addEventListener('astro:page-load', start);
window.addEventListener('pagehide', stop);
window.addEventListener('pageshow', start);
start();
