// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { tick } from 'svelte';
import { trackPage } from '$app/state';
import type { SubmitFunction } from '$app/forms';
import { actionPayload, type ActionOk } from '@bagel/kit';

type Reply = ActionOk & { code?: string };
type Translate = (key: 'spotify.app.invalidKeys' | 'spotify.app.saveFailed') => string;

function refusal(reply: Reply | undefined, t: Translate): string {
  if (reply?.code === 'invalid_client') return t('spotify.app.invalidKeys');
  return reply?.error || t('spotify.app.saveFailed');
}

export function spotifyConnect(accepted: (clientId: string) => string | null, t: Translate) {
  const active = trackPage();
  let busy = $state(false);
  let error = $state('');

  function clearError() {
    error = '';
  }

  const submit: SubmitFunction = ({ cancel, formElement, formData }) => {
    if (busy) return cancel();
    busy = true;
    clearError();
    return async ({ result }) => {
      try {
        if (!(await active()) || !formElement.isConnected) return;
        const reply = actionPayload<Reply>(result);
        if (result.type !== 'success' || reply?.ok !== true) {
          error = refusal(reply, t);
          return;
        }
        const href = accepted(String(formData.get('client_id')).trim());
        await tick();
        if (href) window.location.assign(href);
      } finally {
        busy = false;
      }
    };
  };

  return {
    get busy() { return busy; },
    get error() { return error; },
    submit,
    clearError
  };
}
