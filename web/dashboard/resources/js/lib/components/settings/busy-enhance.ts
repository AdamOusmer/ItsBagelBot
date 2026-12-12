// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { SubmitFunction } from '$app/forms';

export function busyEnhance(
  setBusy: (busy: boolean) => void,
  onDone: (resultType: string) => void,
  { exitAccount = false } = {}
): SubmitFunction {
  return () => {
    setBusy(true);
    return async ({ result, update }) => {
      if (exitAccount && result.type === 'redirect') {
        location.replace(result.location);
        return;
      }
      await update();
      setBusy(false);
      onDone(result.type);
    };
  };
}
