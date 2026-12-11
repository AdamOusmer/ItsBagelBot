// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ResolvedComponent } from '@inertiajs/svelte';
import type { Page } from '@inertiajs/core';
import { ensureCatalog, isLocale } from '@bagel/kit/i18n';
import { groupOf, plainProps } from '@bagel/kit/inertia';
import type { Component } from 'svelte';
import RootLayout from './layouts/RootLayout.svelte';
import AdminLayout from './layouts/AdminLayout.svelte';

const pages = import.meta.glob<ResolvedComponent>('./pages/**/*.svelte');

export function defaultLayout(name: string): Component<any> | Component<any>[] {
  return groupOf(name) === '(admin)' ? [RootLayout, AdminLayout] : RootLayout;
}

export function preloadPage(name: string): Promise<unknown> {
  return pages[`./pages/${name}.svelte`]?.() ?? Promise.resolve();
}

export async function resolvePage(name: string, page?: Page) {
  const locale = page?.props.locale;
  await ensureCatalog(isLocale(locale) ? locale : 'en');
  const module = await pages[`./pages/${name}.svelte`]();
  return { ...module, default: plainProps(module.default) };
}
