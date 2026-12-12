// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { onDestroy } from 'svelte';
import { page as inertia, router } from '@inertiajs/svelte';
import { actionForm } from './actions.svelte';
import { completion, isPrefetch } from './navigation';
import { propsSnapshotter } from './stable-props.svelte';
import { paramsOf, routeIdOf } from './routes';

type ErrorProp = { status?: number; message?: string } | undefined;
type FlashedForm = { status?: number; data?: Record<string, unknown> } | undefined;
type Loose = Record<string, any>;

const snapshotProps = propsSnapshotter();
const plainData: Loose = $derived(snapshotProps(inertia.props));
const hash = $state({ current: typeof location === 'undefined' ? '' : location.hash });

function origin(): string {
  if (typeof location !== 'undefined') return location.origin;
  return (inertia.props as { origin?: string }).origin ?? 'http://localhost';
}

function currentURL(): URL {
  const url = new URL(inertia.url ?? '/', origin());
  if (!url.hash && onPath(url)) url.hash = hash.current;
  return url;
}

function onPath(url: URL): boolean {
  return typeof location !== 'undefined' && location.pathname === url.pathname;
}

function errorProp(): ErrorProp {
  return (inertia.props as { error?: ErrorProp }).error;
}

function flashedForm(): FlashedForm {
  return (inertia.flash as { form?: FlashedForm } | undefined)?.form;
}

export const page = {
  get url() {
    return currentURL();
  },
  get data(): Loose {
    return plainData;
  },
  get params() {
    return paramsOf(inertia.component, currentURL().pathname);
  },
  get route() {
    return { id: routeIdOf(inertia.component, currentURL().pathname) };
  },
  get status() {
    return errorProp()?.status ?? actionForm.status ?? flashedForm()?.status ?? 200;
  },
  get error() {
    const error = errorProp();
    return error ? { message: error.message ?? '' } : null;
  },
  get form(): Loose | null {
    return actionForm.current ?? flashedForm()?.data ?? null;
  },
  get state(): Loose {
    return (inertia.flash?.state as Loose | undefined) ?? {};
  }
};

let activeVisit: string | undefined;

export function trackPage() {
  let mounted = true;
  onDestroy(() => { mounted = false; });
  return async () => {
    while (mounted && activeVisit) await completion(activeVisit);
    return mounted && onPath(currentURL());
  };
}

export const navigating = $state({ to: null as { url: URL } | null, from: null as { url: URL } | null });

const VERSION_URL = '/_app/version.json';
const VERSION_POLL_MS = 60_000;
let builtVersion: string | null = null;

async function checkVersion(): Promise<boolean> {
  builtVersion ??= inertia.version;
  try {
    const response = await fetch(VERSION_URL, { headers: { accept: 'application/json' }, cache: 'no-store' });
    if (!response.ok) return updated.current;
    const { version } = (await response.json()) as { version?: string };
    updated.current = builtVersion !== null && !!version && version !== builtVersion;
  } catch {
    return updated.current;
  }
  return updated.current;
}

export const updated = $state({ current: false, check: checkVersion });

export function startPageSync(): void {
  addEventListener('hashchange', () => (hash.current = location.hash));
  setInterval(() => void updated.check(), VERSION_POLL_MS);
  router.on('navigate', () => {
    hash.current = location.hash;
  });
  router.on('start', (event) => {
    if (isPrefetch(event.detail.visit)) return;
    activeVisit = event.detail.visit.id;
    navigating.from = { url: currentURL() };
    navigating.to = { url: new URL(event.detail.visit.url) };
  });
  router.on('finish', (event) => {
    if (event.detail.visit.id !== activeVisit) return;
    activeVisit = undefined;
    navigating.to = null;
    navigating.from = null;
  });
}
