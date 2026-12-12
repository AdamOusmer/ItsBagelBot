// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { tick } from 'svelte';
import type { SubmitFunction } from '$app/forms';
import { actionPayload, type ActionOk } from '@bagel/kit';

type Reply = ActionOk & { code?: string };
type Translate = (key: 'spotify.app.invalidKeys' | 'spotify.app.saveFailed') => string;

export function spotifyConnect(accepted: () => string | null, t: Translate) {
  let busy = $state(false);
  let error = $state('');

  function clearError() {
    error = '';
  }

  const submit: SubmitFunction = ({ cancel, formElement }) => {
    if (busy) return cancel();
    busy = true;
    clearError();
    return async ({ result }) => {
      busy = false;
      if (!formElement.isConnected) return;
      const reply = actionPayload<Reply>(result);
      if (result.type !== 'success' || reply?.ok !== true) {
        error = reply?.code === 'invalid_client' ? t('spotify.app.invalidKeys') : reply?.error || t('spotify.app.saveFailed');
        return;
      }
      const href = accepted();
      if (!href) return;
      await tick();
      window.location.assign(href);
    };
  };

  return {
    get busy() { return busy; },
    get error() { return error; },
    submit,
    clearError
  };
}
