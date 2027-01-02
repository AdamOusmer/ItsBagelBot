// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { getInitialPageFromDOM, type Page } from '@inertiajs/core';
import { router } from '@inertiajs/svelte';
import { resetActionFormOnNavigate } from './actions.svelte';
import { isOutage, reportOutage } from './failure';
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
  reportOutage(status);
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
    if (isOutage(response.status)) reportFailure(event, response.status);
  });
}
