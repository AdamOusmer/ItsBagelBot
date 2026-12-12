// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { reloadPage, trackPage } from '$app/navigation';
import { actionTarget, postAction } from '#lib/client-actions.svelte';
import type { ActionOk } from '@bagel/kit';
import { toast } from '@bagel/ui/svelte/toast';
import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';

export type SaveOutcome = 'saved' | 'conflict' | 'failed';
type WriteOutcome = SaveOutcome | 'dropped';
type SaveReply = ActionOk & { rev?: number; conflict?: boolean };

const SAVED_RESET_MS = 3000;
const ERROR_RESET_MS = 4000;
const DEFAULT_DEBOUNCE_MS = 700;

export class Autosave {
  status = $state<Record<string, SaveState>>({});
  revision = $state(0);

  #action: string;
  #target = actionTarget();
  #onConflict: () => void;
  #text: { failed: () => string; conflict: () => string };
  #chain: Promise<unknown> = Promise.resolve();
  #generation = 0;
  #pending = new Map<string, { run: () => void; timer: ReturnType<typeof setTimeout> }>();
  #resets = new Map<string, ReturnType<typeof setTimeout>>();
  #detail: (reply: SaveReply) => string | undefined;
  #sequence = 0;
  #latest = new Map<string, number>();
  #confirmed = new Map<string, string>();

  constructor(options: {
    action?: string;
    revision: number;
    onConflict: () => void;
    text: { failed: () => string; conflict: () => string };
    detail?: (reply: SaveReply) => string | undefined;
  }) {
    this.revision = options.revision;
    this.#action = options.action ?? 'save';
    this.#onConflict = options.onConflict;
    this.#text = options.text;
    this.#detail = options.detail ?? (() => undefined);
  }

  #setStatus(key: string, state: SaveState, resetAfterMs?: number) {
    clearTimeout(this.#resets.get(key));
    this.#resets.delete(key);
    this.status = { ...this.status, [key]: state };
    if (resetAfterMs !== undefined) {
      this.#resets.set(key, setTimeout(() => (this.status = { ...this.status, [key]: 'idle' }), resetAfterMs));
    }
  }

  async #write(fields: Record<string, string>, active: ReturnType<typeof trackPage>): Promise<WriteOutcome> {
    const body = { ...fields, expected_rev: String(this.revision) };
    const payload = await postAction<SaveReply>(this.#action, body, this.#target);
    if (!payload?.ok) return this.#rejected(payload, active);
    if (typeof payload.rev === 'number') this.revision = payload.rev;
    return 'saved';
  }

  async #rejected(payload: SaveReply | null, active: ReturnType<typeof trackPage>): Promise<WriteOutcome> {
    if (!(await active())) return 'dropped';
    const refreshed = payload?.conflict && await reloadPage();
    if (!(await active())) return 'dropped';
    if (refreshed) {
      this.#onConflict();
      toast('danger', this.#text.conflict());
      return 'conflict';
    }
    toast('danger', (payload && this.#detail(payload)) || this.#text.failed());
    return 'failed';
  }

  #settle(key: string, ticket: number, outcome: WriteOutcome): SaveOutcome {
    if (this.#latest.get(key) === ticket) {
      if (outcome === 'saved') this.#setStatus(key, 'saved', SAVED_RESET_MS);
      else if (outcome === 'dropped') this.#setStatus(key, 'idle');
      else this.#setStatus(key, 'error', ERROR_RESET_MS);
    }
    return outcome === 'dropped' ? 'conflict' : outcome;
  }

  #enqueue(key: string, fields: Record<string, string>): { ticket: number; outcome: Promise<SaveOutcome> } {
    const ticket = ++this.#sequence;
    this.#latest.set(key, ticket);
    this.#setStatus(key, 'saving');
    const generation = this.#generation;
    const active = trackPage();
    const result = this.#chain.then((): Promise<WriteOutcome> | WriteOutcome =>
      generation === this.#generation ? this.#write(fields, active) : 'dropped');
    this.#chain = result.catch(() => {});
    return { ticket, outcome: result.then((outcome) => this.#settle(key, ticket, outcome)) };
  }

  save(key: string, fields: Record<string, string>): Promise<SaveOutcome> {
    return this.#enqueue(key, fields).outcome;
  }

  async change(key: string, edit: { value: string; before: string; apply: (value: string) => void }): Promise<SaveOutcome> {
    if (!this.#confirmed.has(key)) this.#confirmed.set(key, edit.before);
    edit.apply(edit.value);
    const generation = this.#generation;
    const { ticket, outcome } = this.#enqueue(key, { [key]: edit.value });
    const settled = await outcome;
    if (generation !== this.#generation) return settled;
    if (settled === 'saved') this.#confirmed.set(key, edit.value);
    if (this.#latest.get(key) !== ticket) return settled;
    const confirmed = this.#confirmed.get(key);
    this.#confirmed.delete(key);
    if (settled === 'failed' && confirmed !== undefined) edit.apply(confirmed);
    return settled;
  }

  schedule(key: string, fields: Record<string, string>, delayMs = DEFAULT_DEBOUNCE_MS, settled?: (outcome: SaveOutcome) => void): void {
    clearTimeout(this.#pending.get(key)?.timer);
    const run = () => {
      this.#pending.delete(key);
      void this.save(key, fields).then(settled);
    };
    this.#pending.set(key, { run, timer: setTimeout(run, delayMs) });
  }

  async flush(): Promise<void> {
    for (const { run, timer } of this.#pending.values()) {
      clearTimeout(timer);
      run();
    }
    await this.#chain;
  }

  reset(revision: number): void {
    this.#generation += 1;
    for (const { timer } of this.#pending.values()) clearTimeout(timer);
    this.#pending.clear();
    this.#confirmed.clear();
    this.revision = revision;
  }
}
