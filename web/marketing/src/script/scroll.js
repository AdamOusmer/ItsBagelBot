// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { initLenis, onSmoothScroll } from '@bagel/ui/lib/smooth-scroll';
import { getLangSwitchScrollY } from '../i18n/route-transition';

let smooth = null;

const nativeScroll = {
    get scroll() {
        return window.scrollY;
    },
    get targetScroll() {
        return window.scrollY;
    },
    get velocity() {
        return 0;
    },
    get isScrolling() {
        return false;
    },
    scrollTo(target, options = {}) {
        window.scrollTo({
            left: 0,
            top: target,
            behavior: options.immediate ? 'instant' : 'smooth',
        });
    },
    resize() {},
    on() {},
    off() {},
};

const controller = () => smooth ?? nativeScroll;

function loaderOwnsViewport() {
    const loader = document.getElementById('loader-wrapper');
    if (!loader) return false;
    if (loader.getAttribute('aria-hidden') === 'true') return false;
    return loader.style.display !== 'none';
}

onSmoothScroll((lenis) => {
    smooth = lenis;
    if (loaderOwnsViewport()) lenis.stop();
});

function mountSmoothScroll() {
    void initLenis();
}

if (document.readyState === 'complete') mountSmoothScroll();
else window.addEventListener('load', mountSmoothScroll, {once: true});

function stampCurrentHistoryPosition(left = 0, top = 0) {
    if (!history.state) return;

    history.scrollRestoration = 'manual';
    history.replaceState({
        ...history.state,
        scrollX: left,
        scrollY: top,
    }, '');
}

function jumpToPageTop() {
    controller().resize?.();
    controller().scrollTo(0, {immediate: true, force: true});
    window.scrollTo({left: 0, top: 0, behavior: 'instant'});
    stampCurrentHistoryPosition(0, 0);
}

function clampScroll(top) {
    const max = Math.max(0, document.documentElement.scrollHeight - window.innerHeight);
    return Math.min(Math.max(0, top), max);
}

function restoreRouteScroll(top) {
    const clamped = clampScroll(top);
    controller().resize?.();
    controller().scrollTo(clamped, {immediate: true, force: true});
    window.scrollTo({left: 0, top: clamped, behavior: 'instant'});
    stampCurrentHistoryPosition(0, clamped);
}

let traversedTop = null;
let routeFrame = 0;

// Read when the navigation starts: a scrollend still pending from the last restore lands on the
// new history entry and Astro saves it there. A follow-up frame left over from the previous swap
// would overwrite the saved position the same way. Astro saves on scrollend, which a mid-scroll
// click beats.
document.addEventListener('astro:before-preparation', (event) => {
    cancelAnimationFrame(routeFrame);
    const top = history.state?.scrollY;
    const traversing = event.navigationType === 'traverse';
    traversedTop = traversing && Number.isFinite(top) ? top : null;
    if (!traversing) stampCurrentHistoryPosition(window.scrollX, window.scrollY);
});

let scrolledSinceSwap = false;

for (const type of ['wheel', 'touchstart', 'keydown', 'pointerdown']) {
    window.addEventListener(type, () => { scrolledSinceSwap = true; }, {passive: true, capture: true});
}

// The follow-up frame can land late on a busy main thread, after the reader already moved.
function settleRouteScroll(settle) {
    settle();
    scrolledSinceSwap = false;
    routeFrame = requestAnimationFrame(() => {
        if (!scrolledSinceSwap) settle();
        controller().resize?.();
    });
}

function resetRouteScroll() {
    const keptScrollY = getLangSwitchScrollY() ?? traversedTop;
    if (keptScrollY !== null) settleRouteScroll(() => restoreRouteScroll(keptScrollY));
    else settleRouteScroll(jumpToPageTop);
}

// Pages swap without a view transition: iOS Safari aborts one when the jump to top expands the address bar mid-swap.
document.addEventListener('astro:before-swap', (event) => {
    event.viewTransition?.ready.catch(() => {});
    event.viewTransition?.skipTransition();
});

document.addEventListener('astro:after-swap', resetRouteScroll);

document.addEventListener('itsbagelbot:loader-complete', () => {
    smooth?.start();
}, {once: true});
export default controller;
