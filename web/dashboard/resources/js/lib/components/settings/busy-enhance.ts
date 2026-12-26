// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { SubmitFunction } from '$app/forms';

export function busyEnhance(
  setBusy: (busy: boolean) => void,
  onDone: (resultType: string, status?: number) => void,
  onSuccess?: (formData: FormData) => void
): SubmitFunction {
  return () => {
    setBusy(true);
    return async ({ result, update, formData }) => {
      if (result.type === 'success') onSuccess?.(formData);
      await update();
      setBusy(false);
      onDone(result.type, 'status' in result ? result.status : undefined);
    };
  };
}
