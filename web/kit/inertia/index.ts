// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { toast, toasts } from '@bagel/ui/svelte/toast';
import { getInitialPageFromDOM, type Page } from '@inertiajs/core';
import { router } from '@inertiajs/svelte';
import { get } from 'svelte/store';
import { DEFAULT_LOCALE, isLocale, translate } from '../lib/i18n/messages';
import { resetActionFormOnNavigate } from './actions.svelte';
import { interceptLinks, type ComponentPreloader } from './links';
import { defineDependencies } from './navigation';
import { defineRoutes, type RouteIds } from './routes';
import { startPageSync } from './state.svelte';

export { actionFetch, csrfHeaders, type ActionResult, type SubmitFunction } from './actions.svelte';
export { deferred } from './deferred';
export { groupOf } from './routes';
export { plainProps } from './plain-props';

export type ShimOptions = {
  routes: RouteIds;
  dependencies?: Record<string, string[]>;
  preload: ComponentPreloader;
};

const HISTORY_ACCOUNT_KEY = 'bagel_history_account';

function keepHistoryPerAccount(page: Page | null): void {
  const accountId = String(page?.props.accountId ?? '');
  try {
    if (accountId === sessionStorage.getItem(HISTORY_ACCOUNT_KEY)) return;
    router.clearHistory();
    sessionStorage.setItem(HISTORY_ACCOUNT_KEY, accountId);
  } catch {}
}

function reportFailure(event: Event, status?: number): void {
  event.preventDefault();
  const lang = document.documentElement.lang;
  const key = status === 429 ? 'error.rateLimitedDescription' : 'error.unavailableDescription';
  const message = translate(isLocale(lang) ? lang : DEFAULT_LOCALE, key);
  if (!get(toasts).some((item) => item.text === message)) toast('danger', message);
}

export function installSvelteKitShim({ routes, dependencies = {}, preload }: ShimOptions): void {
  defineRoutes(routes);
  defineDependencies(dependencies);
  keepHistoryPerAccount(getInitialPageFromDOM<Page>('app'));
  router.on('beforeUpdate', ({ detail }) => keepHistoryPerAccount(detail.page));
  startPageSync();
  resetActionFormOnNavigate();
  interceptLinks(preload);
  router.on('networkError', reportFailure);
  router.on('httpException', (event) => {
    const { response } = event.detail;
    if (response.headers['x-inertia']) return;
    if (response.status === 429 || response.status >= 500) reportFailure(event, response.status);
  });
}
