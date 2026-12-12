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

export const { preloadPage, resolvePage } = pageResolver(pages);
