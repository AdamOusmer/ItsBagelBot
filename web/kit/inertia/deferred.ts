// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

const pending = new Promise<never>(() => {});
const settled = new WeakMap<object, Promise<unknown>>();
const scalars = new Map<unknown, Promise<unknown>>();

function cached<T>(value: T): Promise<T> {
  const isObject = typeof value === 'object' && value !== null;
  const store = isObject ? settled : scalars;
  const key = value as object;
  let promise = store.get(key);
  if (!promise) {
    promise = Promise.resolve(value);
    store.set(key, promise);
  }
  return promise as Promise<T>;
}

export function deferred<T>(value: T | undefined): Promise<T> {
  return value === undefined ? pending : cached(value);
}
