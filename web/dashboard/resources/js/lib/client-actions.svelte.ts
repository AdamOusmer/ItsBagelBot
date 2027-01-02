// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { untrack } from 'svelte';
import { actionPayload, DISABLED_TRIGGERS_KEY, type ActionOk } from '@bagel/kit';
import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
import { actionFetch } from '@bagel/kit/inertia';

export async function postAction<T = ActionOk>(action: string, body: FormData, path = ''): Promise<T | null> {
  try {
    const result = await actionFetch(`${path}?/${action}`, body);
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

type TriggerReply = ActionOk & { revision?: number; [DISABLED_TRIGGERS_KEY]?: string };
type TriggerPost = () => Promise<TriggerReply | null>;

export function createTriggerToggle(
  read: () => string,
  onError: () => void,
  inTurn: (post: TriggerPost) => ReturnType<TriggerPost> = (post) => post()
) {
  let value = $state(untrack(read));
  let status = $state<SaveState>('idle');
  let timer: ReturnType<typeof setTimeout> | undefined;
  let chain: Promise<void> = Promise.resolve();
  let pending = 0;
  let unsaved: string | null = null;

  reseedOnChange(read, (next) => {
    if (!pending) value = next;
  });

  function setStatus(next: SaveState, clearAfterMs?: number) {
    clearTimeout(timer);
    status = next;
    if (clearAfterMs) timer = setTimeout(() => { status = 'idle'; }, clearAfterMs);
  }

  function save(next: string) {
    const before = value;
    if (next === before) return;
    const path = location.pathname;
    value = next;
    pending++;
    setStatus('saving');
    chain = chain.then(async () => {
      const from = unsaved ?? before;
      unsaved = null;
      const body = new FormData();
      body.set('before', from);
      body.set(DISABLED_TRIGGERS_KEY, next);
      const payload = await inTurn(() => postAction<TriggerReply>('triggers', body, path));
      pending--;
      if (!payload?.ok) {
        if (pending) unsaved = from;
        else value = from;
        setStatus('error', 4000);
        onError();
        return;
      }
      if (pending) return;
      value = payload[DISABLED_TRIGGERS_KEY] ?? next;
      setStatus('saved', 3000);
    });
  }

  return {
    get value() { return value; },
    get status() { return status; },
    save
  };
}
