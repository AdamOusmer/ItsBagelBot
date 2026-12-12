// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { router } from '@inertiajs/svelte';
import { componentForPath } from './routes';
import { isHashJump, samePage } from './navigation';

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

function pageTarget(anchor: HTMLAnchorElement) {
  if (leavesApp(anchor) || reloads(anchor)) return null;
  const url = new URL(anchor.href, location.href);
  if (url.origin !== location.origin || isHashJump(url)) return null;
  const component = componentForPath(url.pathname);
  return component ? { url, component } : null;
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
  const target = pageTarget(anchor);
  if (!target) return;
  event.preventDefault();
  router.visit(target.url.href, {
    replace: anchor.hasAttribute('data-sveltekit-replacestate'),
    preserveScroll: anchor.hasAttribute('data-sveltekit-noscroll'),
    preserveState: samePage
  });
}

function preload(element: EventTarget | null, pressed = false): void {
  const anchor = anchorOf(element);
  if (!anchor) return;
  const data = option(anchor, 'data-sveltekit-preload-data') === 'hover';
  if (!pressed && !data) return;
  const target = pageTarget(anchor);
  if (!target) return;
  if (data) router.prefetch(target.url.href, { method: 'get' }, { cacheFor: PRELOAD_CACHE });
  void preloadComponent(target.component).catch(() => undefined);
}

function onHover(event: Event): void {
  clearTimeout(hoverTimer);
  hoverTimer = setTimeout(() => preload(event.target), HOVER_DELAY_MS);
}

function onPress(event: Event): void {
  clearTimeout(hoverTimer);
  preload(event.target, true);
}

export function interceptLinks(preloadPage: ComponentPreloader): void {
  preloadComponent = preloadPage;
  document.addEventListener('click', onClick);
  document.addEventListener('mouseover', onHover);
  document.addEventListener('focusin', onHover);
  document.addEventListener('mousedown', onPress);
  document.addEventListener('touchstart', onPress, { passive: true });
}
