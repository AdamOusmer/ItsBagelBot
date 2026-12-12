// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

type DraftValue = string | number | null | undefined;

export function rebaseSongqueueDraft<T extends Record<keyof T, DraftValue>>(draft: T, baseline: T, saved: T): T {
  const next = { ...draft };
  for (const key in saved) {
    if (String(draft[key] ?? '') === String(baseline[key] ?? '')) next[key] = saved[key];
  }
  return next;
}
