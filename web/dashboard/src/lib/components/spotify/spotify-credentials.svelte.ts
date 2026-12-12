// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { SubmitFunction } from '$app/forms';
import { goto, invalidateAll } from '$app/navigation';
import { page } from '$app/state';
import { actionPayload, type ActionOk } from '@bagel/kit';
import { translate, type Locale } from '@bagel/kit/i18n';
import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
import { credentialProblem, type CredentialField } from './spotify-credentials';

type Feedback = ActionOk & { field?: CredentialField };

function refreshApp() {
  const url = new URL(page.url.href);
  if (!url.searchParams.has('e')) return invalidateAll();
  url.searchParams.delete('e');
  return goto(url, { replace: true, refreshAll: true, reset: false, state: page.state });
}

export function spotifyCredentials(saved: (id: string) => void, locale: () => Locale, errorId: string) {
  let busy = $state(false);
  let edited = $state(false);
  let feedback = $state<Feedback>();

  function input(name: CredentialField) {
    const invalid = feedback?.field === name;
    return {
      name, invalid, required: true, disabled: busy,
      autocomplete: 'off' as const,
      spellcheck: false,
      'aria-invalid': invalid || undefined,
      'aria-describedby': invalid ? errorId : undefined,
      oninput: () => {
        edited = true;
        if (!feedback?.field || invalid) feedback = undefined;
      }
    };
  }

  function reset() {
    edited = false;
    feedback = undefined;
  }

  const submit: SubmitFunction = ({ cancel, formData, formElement }) => {
    if (busy) return cancel();
    feedback = credentialProblem(formData, locale());
    if (feedback) {
      void focusFirstInvalid(formElement);
      return cancel();
    }
    busy = true;
    return async ({ result }) => {
      try {
        if (!formElement.isConnected) return;
        const payload = actionPayload<Feedback>(result);
        if (result.type !== 'success' || payload?.ok !== true) {
          feedback = payload ?? {};
          void focusFirstInvalid(formElement);
          return;
        }
        reset();
        saved(String(formData.get('client_id')).trim());
        await refreshApp();
      } finally {
        busy = false;
      }
    };
  };

  return {
    input, submit, reset,
    get busy() { return busy; },
    get edited() { return edited; },
    get error() { return feedback ? feedback.error || translate(locale(), 'spotify.app.saveFailed') : ''; }
  };
}
