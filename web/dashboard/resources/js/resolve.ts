// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ResolvedComponent } from '@inertiajs/svelte';
import { groupOf, pageResolver } from '@bagel/kit/inertia';
import type { Component } from 'svelte';
import RootLayout from './layouts/RootLayout.svelte';
import AppLayout from './layouts/AppLayout.svelte';

type Layout = Component<any>;

// Dev-only pages must stay out of the production glob, or their fixture copy ships to browsers.
const pages = import.meta.env.DEV
  ? import.meta.glob<ResolvedComponent>('./pages/**/*.svelte')
  : import.meta.glob<ResolvedComponent>(['./pages/**/*.svelte', '!./pages/BillingDemoCheckout.svelte']);

export function defaultLayout(name: string): Layout[] {
  return groupOf(name) === '(app)' ? [RootLayout, AppLayout] : [RootLayout];
}

// WebKit keeps a failed module preload across document reloads until a fresh fetch replaces it.
document.addEventListener('error', ({ target }) => {
  if (!(target instanceof HTMLLinkElement) || target.rel !== 'modulepreload') return;
  if (!target.href.startsWith(location.origin + '/build/assets/')) return;
  void fetch(target.href, { cache: 'reload', keepalive: true, mode: 'same-origin' }).catch(() => {});
}, true);

// Vite remembers failed stylesheet URLs, so retrying in the same document can render an unstyled page.
export const { preloadPage, resolvePage } = pageResolver(pages, () => {
  document.body.dataset.sveltekitReload = 'true';
});
