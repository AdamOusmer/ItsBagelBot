// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ResolvedComponent } from '@inertiajs/svelte';
import type { Page } from '@inertiajs/core';
import type { Component } from 'svelte';
import { ensureCatalog, isLocale } from '../lib/i18n/messages';
import PlainPage from './PlainPage.svelte';

type AnyComponent = Component<any>;

const wrapped = new WeakMap<AnyComponent, AnyComponent>();

function plainProps<C extends AnyComponent>(page: C): C {
  let component = wrapped.get(page);
  if (!component) {
    component = ((internals, props) => PlainPage(internals, { page, get props() { return props; } })) as AnyComponent;
    wrapped.set(page, component);
  }
  return component as C;
}

export function pageResolver(pages: Record<string, () => Promise<ResolvedComponent>>, onLoadError?: () => void) {
  let pending: Promise<unknown> = Promise.resolve();

  function preloadPage(name: string): Promise<ResolvedComponent> {
    const load = pages[`./pages/${name}.svelte`];
    if (!load) return Promise.reject(new Error(`Unknown Inertia page: ${name}`));
    const component = load();
    if (onLoadError) void component.catch(onLoadError);
    return component;
  }

  function resolvePage(name: string, page?: Page) {
    const locale = page?.props.locale;
    const catalog = ensureCatalog(isLocale(locale) ? locale : 'en');
    const ready = Promise.all([preloadPage(name), catalog, pending]).then(([module]) => ({
      ...module, default: plainProps(module.default)
    }));
    pending = ready.catch(() => undefined);
    return ready;
  }

  return { preloadPage, resolvePage };
}
