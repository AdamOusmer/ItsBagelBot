// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { router } from '@inertiajs/svelte';
import { componentForPath, isPagePath } from './routes';
import { samePage } from './navigation';
import { updated } from './state.svelte';

export type ComponentPreloader = (component: string) => Promise<unknown>;

const PRELOAD_CACHE = '30s';
const HOVER_DELAY_MS = 20;

let preloadComponent: ComponentPreloader = () => Promise.resolve();
let hoverTimer: ReturnType<typeof setTimeout> | undefined;

function anchorOf(target: EventTarget | null): HTMLAnchorElement | null {
  return target instanceof Element ? target.closest('a[href]') : null;
}

function option(anchor: HTMLAnchorElement, attribute: string): string | null {
  return anchor.closest(`[${attribute}]`)?.getAttribute(attribute) ?? null;
}

function reloads(anchor: HTMLAnchorElement): boolean {
  const value = option(anchor, 'data-sveltekit-reload');
  return value !== null && value !== 'off';
}

function opensElsewhere(anchor: HTMLAnchorElement): boolean {
  const target = anchor.getAttribute('target');
  return target !== null && target !== '_self';
}

function leavesApp(anchor: HTMLAnchorElement): boolean {
  return opensElsewhere(anchor) || anchor.hasAttribute('download') || anchor.relList.contains('external');
}

function pageURL(anchor: HTMLAnchorElement): URL | null {
  if (leavesApp(anchor) || reloads(anchor)) return null;
  const url = new URL(anchor.href, location.href);
  if (url.origin !== location.origin) return null;
  return isPagePath(url.pathname) ? url : null;
}

function isHashJump(url: URL): boolean {
  return url.hash !== '' && url.pathname === location.pathname && url.search === location.search;
}

function modified(event: MouseEvent): boolean {
  return event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey;
}

function handled(event: MouseEvent): boolean {
  return event.defaultPrevented || modified(event);
}

function onClick(event: MouseEvent): void {
  const anchor = anchorOf(event.target);
  if (!anchor || handled(event)) return;
  const url = pageURL(anchor);
  if (!url || isHashJump(url)) return;
  event.preventDefault();
  router.visit(url.href, {
    replace: anchor.hasAttribute('data-sveltekit-replacestate'),
    preserveScroll: anchor.closest('[data-sveltekit-noscroll]') !== null,
    preserveState: samePage
  });
}

function preload(target: EventTarget | null): void {
  if (updated.current) return;
  const anchor = anchorOf(target);
  if (!anchor || option(anchor, 'data-sveltekit-preload-data') === 'off') return;
  const url = pageURL(anchor);
  if (!url || isHashJump(url)) return;
  router.prefetch(url.href, { method: 'get' }, { cacheFor: PRELOAD_CACHE });
  const component = componentForPath(url.pathname);
  if (component) void preloadComponent(component).catch(() => undefined);
}

function onHover(event: Event): void {
  clearTimeout(hoverTimer);
  hoverTimer = setTimeout(() => preload(event.target), HOVER_DELAY_MS);
}

function onPress(event: Event): void {
  clearTimeout(hoverTimer);
  preload(event.target);
}

export function interceptLinks(preloadPage: ComponentPreloader): void {
  preloadComponent = preloadPage;
  const listeners = new AbortController();
  const { signal } = listeners;
  // A failed stylesheet preload stays cached in the document, so the next link must load a fresh one.
  addEventListener('vite:preloadError', () => {
    clearTimeout(hoverTimer);
    listeners.abort();
  }, { once: true });
  document.addEventListener('click', onClick, { signal });
  if (document.body.dataset.sveltekitPreloadData === 'off') return;
  document.addEventListener('mouseover', onHover, { signal });
  document.addEventListener('focusin', onHover, { signal });
  document.addEventListener('mousedown', onPress, { signal });
  document.addEventListener('touchstart', onPress, { passive: true, signal });
}
