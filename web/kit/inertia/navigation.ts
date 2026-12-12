// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { page as inertia, router } from '@inertiajs/svelte';
import type { Page } from '@inertiajs/core';
import { onMount, tick } from 'svelte';

type Endpoint = { url: URL } | null;
type NavigationType = 'enter' | 'form' | 'leave' | 'link' | 'goto' | 'popstate';
type Navigation = {
  from: Endpoint;
  to: Endpoint;
  type: NavigationType;
  willUnload: boolean;
  complete: Promise<void>;
  cancel: () => void;
  resume: () => void;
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

let programmatic: { id: string; finish: () => void } | undefined;
const guards = new Set<(navigation: Navigation) => void>();
let dependencyProps: Record<string, string[]> = {};

export function installNavigation(map: Record<string, string[]>): void {
  dependencyProps = map;
  guardHistory();
}

function here(): URL {
  return new URL(location.href);
}

function navigation(to: URL | null, type: NavigationType, overrides: Partial<Navigation> = {}): Navigation {
  return {
    from: { url: here() },
    to: to ? { url: to } : null,
    type,
    willUnload: type === 'leave',
    complete: Promise.resolve(),
    cancel: () => {},
    resume: () => { if (to) void goto(to); },
    ...overrides
  };
}

function visitType(id?: string): NavigationType {
  return id && programmatic?.id === id ? 'goto' : 'link';
}

function completion(id: string): Promise<void> {
  return new Promise((resolve) => {
    const stop = router.on('finish', ({ detail }) => {
      if (detail.visit.id !== id) return;
      stop();
      void tick().then(resolve);
    });
  });
}

export function samePage(next: Page): boolean {
  return next.component === inertia.component;
}

type Visit = { url: URL; preserveState: unknown; prefetch?: boolean };

function isReload(visit: Visit): boolean {
  return visit.preserveState === true && new URL(visit.url).href === location.href;
}

function isPrefetch(visit: Visit): boolean {
  return visit.prefetch === true;
}

let visitId: string | undefined;
let pageVersion = 0;
let pathVersion = 0;

export function pageKey(url: URL | Location = location): string {
  const path = url.origin + url.pathname;
  if (!url.search) return path;
  const params = new URLSearchParams(url.search);
  params.sort();
  return path + '?' + params.toString();
}

export function trackPage() {
  const source = pageKey();
  const version = pageVersion;
  const path = location.pathname;
  const route = pathVersion;
  return async (scope: 'page' | 'path' = 'page') => {
    while (visitId) await completion(visitId);
    if (scope === 'path') return route === pathVersion && path === location.pathname;
    return version === pageVersion && source === pageKey();
  };
}

export function observeVisits(change: (to: URL | null) => void) {
  let current = pageKey();
  let path = location.pathname;
  function syncPage() {
    const next = pageKey();
    if (next === current) return;
    if (path !== location.pathname) pathVersion++;
    path = location.pathname;
    current = next;
    pageVersion++;
  }
  router.on('navigate', syncPage);
  router.on('clientVisit', syncPage);
  router.on('start', ({ detail: { visit } }) => {
    if (visit.async || isPrefetch(visit)) return;
    visitId = visit.id;
    change(new URL(visit.url));
  });
  router.on('finish', ({ detail: { visit } }) => {
    if (visit.id !== visitId) return;
    syncPage();
    visitId = undefined;
    change(null);
  });
}

export function afterNavigate(callback: (navigation: Navigation) => void): void {
  onMount(() => {
    let last = here();
    callback(navigation(last, 'enter', { from: null }));
    return router.on('navigate', ({ detail }) => {
      const to = here();
      if (to.href === last.href) return;
      const type = detail.type === 'history' ? 'popstate' : visitType(detail.visitId);
      const from = { url: last };
      last = to;
      callback(navigation(to, type, { from }));
    });
  });
}

function blocked(source: URL, target: URL, resume: () => void): boolean {
  let cancelled = false;
  const cancel = () => { cancelled = true; };
  const change = navigation(target, 'popstate', { from: { url: source }, cancel, resume });
  for (const guard of guards) {
    guard(change);
    if (cancelled) return true;
  }
  return false;
}

function guardHistory(): void {
  let position: number = history.state?.page?.rememberedState?.position ?? 0;
  let restoring: { href: string; resume?: () => void } | undefined;
  let replaying = '';

  router.on('beforeUpdate', ({ detail: { page } }) => {
    page.rememberedState = { ...page.rememberedState, position };
  });
  router.on('navigate', ({ detail }) => {
    if (detail.type === 'history') {
      position = history.state?.page?.rememberedState?.position ?? 0;
      return;
    }
    if (detail.type === 'visit') position++;
    if (position) router.remember(position, 'position');
  });

  function handled(event: PopStateEvent) {
    const pending = restoring;
    const resumed = location.href === replaying;
    restoring = undefined;
    replaying = '';
    if (pending?.href === location.href) {
      event.stopImmediatePropagation();
      if (pending.resume) queueMicrotask(pending.resume);
      return true;
    }
    return resumed || !event.state?.page;
  }

  addEventListener('popstate', (event) => {
    if (handled(event)) return;
    const target = here();
    const source = new URL(inertia.url, location.origin);
    const delta = (event.state.page.rememberedState?.position ?? 0) - position;
    if (!delta || source.href === target.href) return;
    const replay = () => {
      replaying = target.href;
      history.go(delta);
    };
    const resume = () => {
      if (restoring) restoring.resume = replay;
      else replay();
    };
    if (blocked(source, target, resume)) {
      event.stopImmediatePropagation();
      restoring = { href: source.href };
      history.go(-delta);
    }
  }, true);
}

export function beforeNavigate(callback: (navigation: Navigation) => void): void {
  onMount(() => {
    let replaying = false;
    const stop = router.on('before', (event) => {
      const { visit } = event.detail;
      if (replaying || isPrefetch(visit)) return;
      if (isReload(visit)) return;
      const cancel = () => {
        event.preventDefault();
        if (programmatic?.id === visit.id) programmatic.finish();
      };
      const resume = () => {
        replaying = true;
        void goto(visit.url, { replace: visit.replace, noScroll: visit.preserveScroll === true });
        replaying = false;
      };
      callback(navigation(new URL(visit.url), visitType(visit.id), { cancel, resume }));
    });
    guards.add(callback);
    const unload = (event: BeforeUnloadEvent) => {
      callback(navigation(null, 'leave', { cancel: () => event.preventDefault() }));
    };
    addEventListener('beforeunload', unload);
    return () => {
      stop();
      guards.delete(callback);
      removeEventListener('beforeunload', unload);
    };
  });
}

export function onNavigate(callback: (navigation: Navigation) => void | Promise<void>): void {
  onMount(() =>
    router.on('start', ({ detail: { visit } }) => {
      if (isReload(visit) || isPrefetch(visit)) return;
      void callback(navigation(new URL(visit.url), visitType(visit.id), { complete: completion(visit.id) }));
    })
  );
}

export function isHashJump(target: URL): boolean {
  if (!target.hash) return false;
  const current = here();
  current.hash = target.hash;
  return current.href === target.href;
}

export function goto(url: string | URL, options: GotoOptions = {}): Promise<void> {
  const target = new URL(String(url), location.href);
  if (isHashJump(target)) {
    location.hash = target.hash;
    return Promise.resolve();
  }
  return new Promise((resolve) => {
    const finish = () => {
      if (programmatic?.finish === finish) programmatic = undefined;
      resolve();
    };
    router.visit(target.href, {
      replace: options.replace ?? options.replaceState,
      preserveScroll: options.noScroll ?? options.reset === false,
      preserveState: samePage,
      fresh: options.invalidateAll ?? options.refreshAll,
      onBefore: ({ id }) => { programmatic = { id, finish }; },
      onBeforeUpdate: (next) => {
        if (options.state && new URL(next.url, location.href).pathname === target.pathname) next.flash.state = options.state;
      },
      onFinish: finish
    });
  });
}

export function reloadPage(dependency?: Dependency, { rejectOnNetworkError = false } = {}): Promise<boolean> {
  router.flushAll();
  const only = typeof dependency === 'string' ? dependencyProps[dependency] : undefined;
  let loaded = false;
  return new Promise((resolve, reject) =>
    router.reload({
      only,
      onNetworkError: () => {
        if (rejectOnNetworkError) reject(new Error('network error'));
      },
      onSuccess: () => { loaded = true; },
      onFinish: () => resolve(loaded)
    })
  );
}

export async function invalidate(dependency?: Dependency): Promise<void> {
  await reloadPage(dependency, { rejectOnNetworkError: true });
}

export const refreshAll = invalidate;
export const invalidateAll = invalidate;

function shallow(url: string | URL, state: Record<string, unknown>) {
  const target = new URL(String(url), location.href);
  return {
    url: target.pathname + target.search + target.hash,
    flash: { state },
    preserveScroll: true,
    preserveState: true
  };
}

export function pushState(url: string | URL, state: Record<string, unknown>): void {
  router.push(shallow(url, state));
}

export function replaceState(url: string | URL, state: Record<string, unknown>, onSuccess?: () => void): void {
  router.replace({ ...shallow(url, state), onSuccess });
}
