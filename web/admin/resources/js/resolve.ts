// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ResolvedComponent } from '@inertiajs/svelte';
import { groupOf, pageResolver } from '@bagel/kit/inertia';
import type { Component } from 'svelte';
import RootLayout from './layouts/RootLayout.svelte';
import AdminLayout from './layouts/AdminLayout.svelte';

const pages = import.meta.glob<ResolvedComponent>('./pages/**/*.svelte');

export function defaultLayout(name: string): Component<any> | Component<any>[] {
  return groupOf(name) === '(admin)' ? [RootLayout, AdminLayout] : RootLayout;
}

export const { preloadPage, resolvePage } = pageResolver(pages);
