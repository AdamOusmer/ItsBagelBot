// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

const DEFAULT_SELECTOR = 'main > header, main > section, main > div > section, main > .seam, footer';
const ROOT_MARGIN = '25% 0px 25% 0px';

type Stage = {
    observer: IntersectionObserver;
    listeners: Map<Element, (shown: boolean) => void>;
    inView: Map<Element, boolean>;
};

const stages = new WeakMap<Document, Stage>();

type Registry = {
    ours: WeakSet<Animation>;
    paused: Map<Element, Animation[]>;
};

function isPausable(animation: Animation, timeline: AnimationTimeline): boolean {
    return (
        animation.timeline === timeline &&
        animation.effect?.getTiming().iterations === Infinity &&
        animation.playState === 'running'
    );
}

function pausableAnimations(el: Element): Animation[] {
    if (typeof el.getAnimations !== 'function') return [];
    const timeline = el.ownerDocument.timeline;
    return el.getAnimations({ subtree: true }).filter((animation) => isPausable(animation, timeline));
}

function playTarget(registry: Registry, el: Element): void {
    for (const animation of registry.paused.get(el) ?? []) {
        if (registry.ours.delete(animation)) animation.play();
    }
    registry.paused.delete(el);
}

function pauseTarget(registry: Registry, el: Element): void {
    playTarget(registry, el);
    const list = pausableAnimations(el);
    for (const animation of list) {
        animation.pause();
        registry.ours.add(animation);
    }
    registry.paused.set(el, list);
}

function onIntersections(registry: Registry, entries: IntersectionObserverEntry[]): void {
    for (const entry of entries) {
        if (entry.isIntersecting) playTarget(registry, entry.target);
        else pauseTarget(registry, entry.target);
    }
}

export function watchOffstage(root: ParentNode = document, selector = DEFAULT_SELECTOR): () => void {
    if (typeof IntersectionObserver === 'undefined') return () => {};

    const targets = Array.from(root.querySelectorAll<HTMLElement>(selector));
    if (!targets.some((el) => typeof el.getAnimations === 'function')) return () => {};

    const registry: Registry = { ours: new WeakSet(), paused: new Map() };
    const observer = new IntersectionObserver((entries) => onIntersections(registry, entries), {
        rootMargin: ROOT_MARGIN,
    });
    for (const el of targets) observer.observe(el);

    return () => {
        observer.disconnect();
        for (const el of Array.from(registry.paused.keys())) playTarget(registry, el);
    };
}

function report(stage: Stage, el: Element): void {
    const shown = stage.inView.get(el) === true && !el.ownerDocument.hidden;
    stage.listeners.get(el)?.(shown);
}

function stageFor(doc: Document): Stage {
    const known = stages.get(doc);
    if (known) return known;
    const stage: Stage = {
        listeners: new Map(),
        inView: new Map(),
        observer: new IntersectionObserver(
            (entries) => {
                for (const entry of entries) {
                    stage.inView.set(entry.target, entry.isIntersecting);
                    report(stage, entry.target);
                }
            },
            { rootMargin: ROOT_MARGIN },
        ),
    };
    doc.addEventListener('visibilitychange', () => {
        for (const el of Array.from(stage.listeners.keys())) report(stage, el);
    });
    stages.set(doc, stage);
    return stage;
}

export function watchOnstage(el: Element, onChange: (shown: boolean) => void): () => void {
    if (typeof IntersectionObserver === 'undefined') {
        onChange(true);
        return () => {};
    }
    const stage = stageFor(el.ownerDocument);
    stage.listeners.set(el, onChange);
    stage.observer.observe(el);
    return () => {
        stage.observer.unobserve(el);
        stage.listeners.delete(el);
        stage.inView.delete(el);
    };
}
