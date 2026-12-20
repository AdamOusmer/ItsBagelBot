// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ResolvedComponent } from '@inertiajs/svelte';
import type { Page } from '@inertiajs/core';
import { ensureCatalog, isLocale } from '@bagel/kit/i18n';
import { groupOf, plainProps } from '@bagel/kit/inertia';
import type { Component } from 'svelte';
import RootLayout from './layouts/RootLayout.svelte';
import AppLayout from './layouts/AppLayout.svelte';

type PageModule = () => Promise<ResolvedComponent>;
type Layout = Component<any>;

// Dev-only pages must stay out of the production glob, or their fixture copy ships to browsers.
const pages: Record<string, PageModule> = import.meta.env.DEV
  ? import.meta.glob<ResolvedComponent>('./pages/**/*.svelte')
  : import.meta.glob<ResolvedComponent>(['./pages/**/*.svelte', '!./pages/BillingDemoCheckout.svelte']);

async function defaultLayout(name: string): Promise<Layout[]> {
  if (name === 'OverlaysHub' || name === 'OverlaysBrowse') {
    const { default: OverlaysLayout } = await import('./layouts/OverlaysLayout.svelte');
    return [RootLayout, AppLayout, OverlaysLayout];
  }
  return groupOf(name) === '(app)' ? [RootLayout, AppLayout] : [RootLayout];
}

export function preloadPage(name: string): Promise<unknown> {
  return pages[`./pages/${name}.svelte`]?.() ?? Promise.resolve();
}

export async function resolvePage(name: string, page?: Page) {
  const locale = page?.props.locale;
  await ensureCatalog(isLocale(locale) ? locale : 'en');
  const load = pages[`./pages/${name}.svelte`];
  if (!load) throw new Error(`Unknown Inertia page: ${name}`);
  const module = await load();
  return { default: plainProps(module.default), layout: module.layout ?? await defaultLayout(name) };
}
