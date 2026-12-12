// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export function timerEnabledForSave(draft: boolean, committed?: boolean, live?: boolean): boolean {
  return draft === committed ? (live ?? draft) : draft;
}
