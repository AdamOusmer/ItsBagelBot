// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

// The entry stylesheet always links first; app.css must stay here so its @layer order is declared before any block sheet.
import '../css/app.css';
import { createInertiaApp, http, page, router } from '@inertiajs/svelte';
import type { HttpRequestConfig } from '@inertiajs/core';
import { isLocale, translate } from '@bagel/kit/i18n';
import { toast } from '@bagel/ui/svelte/toast';
import { installSvelteKitShim } from '@bagel/kit/inertia';
import { hydrate, mount } from 'svelte';
import { defaultLayout, preloadPage, resolvePage } from './resolve';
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

function markDashboardRequest(config: HttpRequestConfig): HttpRequestConfig {
  if (!config.headers?.['X-Inertia']) return config;
  if (typeof page.props.board === 'string') config.headers['X-Dashboard-Board'] = page.props.board;
  if (config.method !== 'get') return config;
  const url = new URL(config.url, location.href);
  url.searchParams.set('inertia', '');
  return { ...config, url: url.href };
}

installSvelteKitShim({ routes: routeIds, dependencies, preload: preloadPage });
registerServiceWorker();
http.onRequest(markDashboardRequest);

function reportVisitFailure(status: number): void {
  const locale = document.documentElement.lang;
  const key = status === 429 ? 'error.rateLimitedDescription' : 'error.unavailableDescription';
  toast('danger', translate(isLocale(locale) ? locale : 'en', key));
}

router.on('httpException', (event) => {
  const { status, headers } = event.detail.response;
  if (headers['x-inertia']) return;
  if (status !== 429 && status < 500) return;
  event.preventDefault();
  reportVisitFailure(status);
});

// Vite remembers failed stylesheet URLs, so retrying in the same document can render an unstyled page.
addEventListener('vite:preloadError', () => {
  document.body.dataset.sveltekitReload = 'true';
}, { once: true });

router.on('networkError', (event) => {
  event.preventDefault();
  reportVisitFailure(0);
});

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
