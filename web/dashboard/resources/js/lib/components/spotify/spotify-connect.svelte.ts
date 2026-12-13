// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { tick } from 'svelte';
import { router } from '@inertiajs/svelte';
import { onNavigate } from '$app/navigation';
import type { ActionResult, SubmitFunction } from '$app/forms';
import { actionPayload, type ActionOk } from '@bagel/kit';
import type { I18n } from '@bagel/kit/i18n/context';
import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
import { credentialProblem, type CredentialField } from './spotify-credentials';

type Reply = ActionOk & { code?: string; field?: CredentialField };

function rememberApp(clientId: string) {
  const url = new URL(location.href);
  url.searchParams.delete('e');
  const saved = { errorSlug: '', app: { present: true, clientId } };
  return new Promise<void>((resolve) => router.replace({
    url: url.pathname + url.search + url.hash,
    preserveScroll: true,
    preserveState: true,
    props: (props) => props.spotify
      ? { ...props, spotify: { ...props.spotify, ...saved } }
      : { ...props, ...saved },
    onFinish: () => resolve()
  }));
}

export function spotifyConnect(accepted: () => string | null, t: I18n['t'], errorId: string) {
  let leaving: Promise<void> | undefined;
  onNavigate(({ complete }) => { leaving = complete; });

  let busy = $state(false);
  let edited = $state(false);
  let problem = $state<ReturnType<typeof credentialProblem>>();
  let refusal = $state<Reply>();
  const invalid = $derived(problem?.field ?? refusal?.field);

  function clearError() {
    problem = undefined;
    refusal = undefined;
  }

  function input(name: CredentialField) {
    const failed = invalid === name;
    return {
      name,
      required: true,
      disabled: busy,
      autocomplete: 'off' as const,
      spellcheck: false,
      invalid: failed,
      'aria-invalid': failed || undefined,
      'aria-describedby': failed ? errorId : undefined,
      oninput: () => {
        edited = true;
        if (!invalid || failed) clearError();
      }
    };
  }

  function message() {
    if (problem) {
      const field = t(problem.field === 'client_id' ? 'spotify.app.clientIdLabel' : 'spotify.app.clientSecretLabel');
      return t(problem.key, { field });
    }
    if (!refusal) return '';
    if (refusal.code === 'invalid_client') return t('spotify.app.invalidKeys');
    return refusal.error || t('spotify.app.unavailable');
  }

  function approved(result: ActionResult, form: HTMLFormElement) {
    const reply = actionPayload<Reply>(result);
    if (result.type === 'success' && reply?.ok === true) return true;
    refusal = reply ?? {};
    if (refusal.field) void focusFirstInvalid(form);
    return false;
  }

  const submit: SubmitFunction = ({ cancel, formElement, formData }) => {
    if (busy) return cancel();
    refusal = undefined;
    problem = credentialProblem(formData);
    if (problem) {
      void focusFirstInvalid(formElement);
      return cancel();
    }
    busy = true;
    return async ({ result }) => {
      try {
        await leaving;
        if (!formElement.isConnected || !approved(result, formElement)) return;
        await rememberApp(String(formData.get('client_id')).trim());
        edited = false;
        const href = accepted();
        await tick();
        if (href) window.location.assign(href);
      } finally {
        busy = false;
      }
    };
  };

  return {
    get busy() { return busy; },
    get edited() { return edited; },
    get error() { return message(); },
    input,
    submit,
    clearError
  };
}
