// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { page as inertia, router } from '@inertiajs/svelte';
import type { Page } from '@inertiajs/core';
import { onMount, tick } from 'svelte';
import { setShallow } from './state.svelte';

type Endpoint = { url: URL } | null;
type NavigationType = 'enter' | 'form' | 'leave' | 'link' | 'goto' | 'popstate';
type Navigation = {
  from: Endpoint;
  to: Endpoint;
  type: NavigationType;
  willUnload: boolean;
  complete: Promise<void>;
  cancel: () => void;
};
type GotoOptions = {
  replace?: boolean;
  replaceState?: boolean;
  reset?: boolean;
  noScroll?: boolean;
  keepFocus?: boolean;
  refreshAll?: boolean;
  invalidateAll?: boolean;
  state?: Record<string, unknown>;
};
type Dependency = string | URL | ((url: URL) => boolean);

let previous: URL | null = null;
let dependencyProps: Record<string, string[]> = {};

export function defineDependencies(map: Record<string, string[]>): void {
  dependencyProps = map;
}

function here(): URL {
  return new URL(location.href);
}

function navigation(to: URL | null, type: NavigationType, complete: Promise<void>, cancel: () => void = () => {}): Navigation {
  return { from: previous ? { url: previous } : { url: here() }, to: to ? { url: to } : null, type, willUnload: false, complete, cancel };
}

function nextNavigate(): Promise<void> {
  return new Promise((resolve) => {
    const settle = () => {
      stopNavigate();
      stopFinish();
      void tick().then(() => resolve());
    };
    const stopNavigate = router.on('navigate', settle);
    const stopFinish = router.on('finish', settle);
  });
}

export function samePage(next: Page): boolean {
  return next.component === inertia.component;
}

type Visit = { url: URL; preserveState: unknown; prefetch?: boolean };

function isReload(visit: Visit): boolean {
  return visit.preserveState === true && new URL(visit.url).href === location.href;
}

export function isPrefetch(visit: Visit): boolean {
  return visit.prefetch === true;
}

export function afterNavigate(callback: (navigation: Navigation) => void): void {
  onMount(() => {
    previous = here();
    callback({ ...navigation(previous, 'enter', Promise.resolve()), from: null });
    let reloading = false;
    let visiting = false;
    let last = here();
    const stopStart = router.on('start', (event) => {
      if (isPrefetch(event.detail.visit)) return;
      reloading = isReload(event.detail.visit);
      visiting = true;
    });
    const stopNavigate = router.on('navigate', () => {
      const skipped = reloading;
      const type: NavigationType = visiting ? 'link' : 'popstate';
      reloading = visiting = false;
      const to = here();
      const unchanged = type === 'popstate' && to.href === last.href;
      last = to;
      if (skipped || unchanged) return;
      callback(navigation(to, type, Promise.resolve()));
      previous = to;
    });
    return () => {
      stopStart();
      stopNavigate();
    };
  });
}

export function beforeNavigate(callback: (navigation: Navigation) => void): void {
  onMount(() => {
    const stop = router.on('before', (event) => {
      if (isReload(event.detail.visit) || isPrefetch(event.detail.visit)) return true;
      let cancelled = false;
      callback(navigation(new URL(event.detail.visit.url), 'link', nextNavigate(), () => (cancelled = true)));
      return !cancelled;
    });
    const unload = (event: BeforeUnloadEvent) => {
      callback({ ...navigation(null, 'leave', Promise.resolve(), () => event.preventDefault()), willUnload: true });
    };
    addEventListener('beforeunload', unload);
    return () => {
      stop();
      removeEventListener('beforeunload', unload);
    };
  });
}

export function onNavigate(callback: (navigation: Navigation) => void | Promise<void>): void {
  onMount(() =>
    router.on('start', (event) => {
      if (isReload(event.detail.visit) || isPrefetch(event.detail.visit)) return;
      void callback(navigation(new URL(event.detail.visit.url), 'link', nextNavigate()));
    })
  );
}

function isHashJump(target: URL): boolean {
  return target.hash !== '' && target.origin === location.origin && target.pathname === location.pathname && target.search === location.search;
}

export function goto(url: string | URL, options: GotoOptions = {}): Promise<void> {
  const target = new URL(String(url), location.href);
  if (isHashJump(target)) {
    location.hash = target.hash;
    return Promise.resolve();
  }
  return new Promise((resolve) =>
    router.visit(target.href, {
      replace: options.replace ?? options.replaceState,
      preserveScroll: options.noScroll ?? options.reset === false,
      preserveState: samePage,
      onSuccess: () => { if (options.state) setShallow(null, options.state); },
      onFinish: () => resolve()
    })
  );
}

function reload(only?: string[]): Promise<void> {
  router.flushAll();
  return new Promise((resolve, reject) =>
    router.reload({
      only,
      onNetworkError: () => reject(new Error('network error')),
      onFinish: () => resolve()
    })
  );
}

export function refreshAll(): Promise<void> {
  return reload();
}

export const invalidateAll = refreshAll;

export function invalidate(dependency: Dependency): Promise<void> {
  return reload(typeof dependency === 'string' ? dependencyProps[dependency] : undefined);
}

function shallow(method: 'pushState' | 'replaceState', url: string | URL, state: Record<string, unknown>): void {
  const target = new URL(String(url), location.href);
  history[method](history.state, '', target);
  setShallow(target.pathname + target.search + target.hash, state);
}

export function pushState(url: string | URL, state: Record<string, unknown>): void {
  shallow('pushState', url, state);
}

export function replaceState(url: string | URL, state: Record<string, unknown>): void {
  shallow('replaceState', url, state);
}
