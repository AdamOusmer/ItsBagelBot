// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

// The entry stylesheet always links first; app.css must stay here so its @layer order is declared before any block sheet.
import '../css/app.css';
import { createInertiaApp, http, page } from '@inertiajs/svelte';
import type { HttpRequestConfig } from '@inertiajs/core';
import { installSvelteKitShim } from '@bagel/kit/inertia';
import { hydrate, mount } from 'svelte';
import { preloadPage, resolvePage } from './resolve';
import { dependencies, routeIds } from './routes';

type TrustedTypes = { createPolicy(name: string, rules: { createScriptURL(url: string): string }): { createScriptURL(url: string): string } };

function registerServiceWorker(): void {
  if (import.meta.env.DEV || !('serviceWorker' in navigator)) return;
  const scriptURL = '/service-worker.js';
  const trustedTypes = (globalThis as { trustedTypes?: TrustedTypes }).trustedTypes;
  const policy = trustedTypes?.createPolicy('sveltekit-trusted-url', { createScriptURL: (url) => url });
  const sanitised = policy?.createScriptURL(scriptURL) ?? scriptURL;
  addEventListener('load', () => void navigator.serviceWorker.register(sanitised, { type: 'module' }));
}

function markInertiaRead(config: HttpRequestConfig): HttpRequestConfig {
  if (config.method !== 'get' || !config.headers?.['X-Inertia']) return config;
  const url = new URL(config.url, location.href);
  if (typeof page.props.board === 'string') config.headers['X-Dashboard-Board'] = page.props.board;
  url.searchParams.set('inertia', '');
  return { ...config, url: url.href };
}

installSvelteKitShim({ routes: routeIds, dependencies, preload: preloadPage });
registerServiceWorker();
http.onRequest(markInertiaRead);

void createInertiaApp({
  progress: false,
  resolve: resolvePage,
  setup({ el, App, props }) {
    if (!el) return;
    if (el.dataset.serverRendered === 'true') hydrate(App, { target: el, props });
    else mount(App, { target: el, props });
    document.querySelector('.setup-sky--boot')?.remove();
  }
});
