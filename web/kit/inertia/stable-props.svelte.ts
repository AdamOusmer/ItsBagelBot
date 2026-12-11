// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { page as inertia } from '@inertiajs/svelte';

type Props = Record<string, unknown>;

const NONE: ReadonlySet<string> = new Set();

function isObject(value: unknown): value is object {
  return typeof value === 'object' && value !== null;
}

function same(a: unknown, b: unknown): boolean {
  if (a === b) return true;
  if (!isObject(a) || !isObject(b)) return false;
  if (Array.isArray(a) !== Array.isArray(b)) return false;
  const left = a as Props;
  const right = b as Props;
  const keys = Object.keys(left);
  return keys.length === Object.keys(right).length && keys.every((key) => same(left[key], right[key]));
}

function pendingKeys(): ReadonlySet<string> {
  const groups = inertia.deferredProps ?? {};
  return new Set(Object.values(groups).flatMap((paths) => paths.map((path) => path.split('.')[0])));
}

function settle(previous: Props, next: Props, pending: ReadonlySet<string>): Props {
  const settled: Props = {};
  for (const key of Object.keys(next)) settled[key] = same(previous[key], next[key]) ? previous[key] : next[key];
  for (const key of pending) if (next[key] === undefined && previous[key] !== undefined) settled[key] = previous[key];
  return settled;
}

export function propsSnapshotter(): (props: Props) => Props {
  let view = '';
  let shown: Props = {};
  return (props) => {
    const here = `${inertia.component}|${inertia.url}`;
    const keep = here === view;
    shown = settle(keep ? shown : {}, $state.snapshot(props) as Props, keep ? pendingKeys() : NONE);
    view = here;
    return shown;
  };
}
