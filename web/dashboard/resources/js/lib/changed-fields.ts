// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export function changedFields<T extends object>(before: T, after: T): Partial<T> {
  const saved = new Map<string, unknown>(Object.entries(before));
  return Object.fromEntries(
    Object.entries(after).filter(([key, value]) => String(value ?? '') !== String(saved.get(key) ?? ''))
  ) as Partial<T>;
}

export function rebaseFields<T extends object>(before: T, after: T, latest: T): T {
  return { ...latest, ...changedFields(before, after) };
}
