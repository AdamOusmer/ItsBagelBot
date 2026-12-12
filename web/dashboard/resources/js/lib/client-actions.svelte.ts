// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { objectToFormData } from '@inertiajs/core';
import { untrack } from 'svelte';
import { page } from '$app/state';
import { trackPage } from '$app/navigation';
import { actionPayload, DISABLED_TRIGGERS_KEY, type ActionOk } from '@bagel/kit';
import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
import { actionFetch } from '@bagel/kit/inertia';

export function actionTarget() {
  return { path: page.url.pathname, board: page.data.board };
}

export async function postAction<T = ActionOk>(
  action: string, body: FormData | Record<string, string>, target: string | ReturnType<typeof actionTarget> = ''
): Promise<T | null> {
  if (typeof target !== 'string' && target.board !== page.data.board) return null;
  const path = typeof target === 'string' ? target : target.path;
  try {
    const data = body instanceof FormData ? body : objectToFormData(body);
    const result = await actionFetch(`${path}?/${action}`, data);
    return actionPayload<T>(result) ?? null;
  } catch {
    return null;
  }
}

export function reseedOnChange<T>(read: () => T, apply: (next: T) => void): void {
  let seed = untrack(read);
  $effect(() => {
    const next = read();
    if (next !== seed) {
      seed = next;
      apply(next);
    }
  });
}

export function createTriggerToggle(read: () => string, onError: () => void) {
  const target = actionTarget();
  let confirmed = untrack(read);
  let value = $state(confirmed);
  let status = $state<SaveState>('idle');
  let timer: ReturnType<typeof setTimeout> | undefined;
  let chain: Promise<void> = Promise.resolve();

  reseedOnChange(read, (next) => {
    confirmed = next;
    value = next;
  });

  function setStatus(next: SaveState, clearAfterMs?: number) {
    clearTimeout(timer);
    status = next;
    if (clearAfterMs) timer = setTimeout(() => { status = 'idle'; }, clearAfterMs);
  }

  function save(next: string) {
    if (next === value) return;
    const active = trackPage();
    value = next;
    setStatus('saving');
    chain = chain.then(async () => {
      const payload = await postAction('triggers', { [DISABLED_TRIGGERS_KEY]: next }, target);
      if (payload?.ok) confirmed = next;
      if (value !== next || !(await active())) return;
      if (payload?.ok) {
        setStatus('saved', 3000);
        return;
      }
      value = confirmed;
      setStatus('error', 4000);
      onError();
    });
  }

  return {
    get value() { return value; },
    get status() { return status; },
    save
  };
}
