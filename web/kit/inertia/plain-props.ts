// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { Component } from 'svelte';
import PlainPage from './PlainPage.svelte';

type AnyComponent = Component<any>;

const wrapped = new WeakMap<AnyComponent, AnyComponent>();

export function plainProps<C extends AnyComponent>(page: C): C {
  let component = wrapped.get(page);
  if (!component) {
    component = ((internals, props) => PlainPage(internals, { page, get props() { return props; } })) as AnyComponent;
    wrapped.set(page, component);
  }
  return component as C;
}
