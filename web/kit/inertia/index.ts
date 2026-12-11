// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { resetActionFormOnNavigate } from './actions.svelte';
import { interceptLinks, type ComponentPreloader } from './links';
import { defineDependencies } from './navigation';
import { defineRoutes } from './routes';
import { startPageSync } from './state.svelte';

export { actionFetch, csrfHeaders, type ActionResult, type SubmitFunction } from './actions.svelte';
export { deferred } from './deferred';
export { groupOf } from './routes';
export { plainProps } from './plain-props';

export type ShimOptions = {
  routes: Record<string, string>;
  dependencies?: Record<string, string[]>;
  preload: ComponentPreloader;
};

export function installSvelteKitShim({ routes, dependencies = {}, preload }: ShimOptions): void {
  defineRoutes(routes);
  defineDependencies(dependencies);
  startPageSync();
  resetActionFormOnNavigate();
  interceptLinks(preload);
}
