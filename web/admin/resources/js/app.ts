// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import '../css/app.css';
import { createInertiaApp } from '@inertiajs/svelte';
import { installSvelteKitShim } from '@bagel/kit/inertia';
import { mount, hydrate } from 'svelte';
import { defaultLayout, preloadPage, resolvePage } from './resolve';
import { dependencies, routeIds } from './routes';

installSvelteKitShim({ routes: routeIds, dependencies, preload: preloadPage });

void createInertiaApp({
  progress: false,
  layout: defaultLayout,
  resolve: resolvePage,
  setup({ el, App, props }) {
    if (!el) return;
    if (el.dataset.serverRendered === 'true') hydrate(App, { target: el, props });
    else mount(App, { target: el, props });
  }
});
