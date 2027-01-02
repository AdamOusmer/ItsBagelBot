// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { onMount, untrack } from 'svelte';
import { livePoll } from '@bagel/ui/lib/live-poll';
import { toast } from '@bagel/ui/svelte/toast';
import { getI18n, type ActionOk } from '@bagel/kit';
import { postAction } from '#lib/client-actions.svelte';
import type { LineCommand, QueueLine } from '#lib/wire/playqueue';

export type LineReply = ActionOk & { reason?: string; line?: QueueLine | null };

const BUSY_LINE_MS = 3000;
const QUIET_LINE_MS = 12_000;

const REFUSED: Readonly<Record<string, string>> = Object.freeze({
  off: 'playQueue.refused.off',
  invalid: 'playQueue.refused.invalid',
  empty: 'playQueue.refused.empty',
  gone: 'playQueue.refused.gone',
  refused: 'playQueue.refused.refused',
  already: 'playQueue.refused.already',
  missing: 'playQueue.refused.missing',
  lookup: 'playQueue.refused.lookup',
  changed: 'playQueue.refused.changed',
  list_full: 'playQueue.refused.listFull'
});

export class LiveLine {
  current = $state.raw<QueueLine>()!;
  running = $state<string | null>(null);
  now = $state(0);
  private poll?: AbortController;
  private skew = 0;
  private readonly t = getI18n().t;

  constructor(line: () => QueueLine) {
    this.current = untrack(line);
    this.now = this.current.at;
    onMount(() => this.follow());
  }

  get open(): boolean {
    const { open, closesAt } = this.current;
    return open && (!closesAt || closesAt > this.now);
  }

  get busy(): boolean {
    return this.running !== null;
  }

  private get active(): boolean {
    return this.current.open || this.current.total > 0 || this.current.playing.length > 0;
  }

  private follow(): () => void {
    this.skew = this.current.at - Date.now();
    const clock = setInterval(() => { this.now = Date.now() + this.skew; }, 1000);
    const delay = () => (this.active ? BUSY_LINE_MS : QUIET_LINE_MS);
    const stop = livePoll(async () => {
      if (!this.busy && !document.hidden) await this.read();
      return false;
    }, { firstDelayMs: delay(), delayMs: delay, timeoutMs: Infinity, hiddenDelayMs: QUIET_LINE_MS, refreshOnVisible: true });
    return () => {
      stop();
      this.poll?.abort();
      clearInterval(clock);
    };
  }

  private async read() {
    const request = new AbortController();
    this.poll = request;
    const next = await fetch('/playqueue/live', { signal: request.signal })
      .then((response) => (response.ok ? response.json() as Promise<QueueLine> : null))
      .catch(() => null);
    if (!request.signal.aborted) this.show(next);
  }

  private show(next: QueueLine | null) {
    if (!next || next.degraded) {
      this.current = { ...this.current, degraded: true };
      return;
    }
    this.current = next;
    this.skew = Math.max(this.skew, next.at - Date.now());
    this.now = Date.now() + this.skew;
  }

  run = async (command: LineCommand | 'block' | 'unblock', fields: Record<string, string | string[]> = {}): Promise<boolean> => {
    if (this.busy) return false;
    this.running = command;
    this.poll?.abort();
    const body = new FormData();
    for (const [name, values] of Object.entries(fields)) {
      for (const value of [values].flat()) body.append(name, value);
    }
    try {
      const reply = await postAction<LineReply>(command, body);
      if (reply?.line) this.show(reply.line);
      if (!reply?.ok) toast('danger', this.t(REFUSED[reply?.reason ?? ''] ?? 'playQueue.actionFailed'));
      return reply?.ok === true;
    } finally {
      this.running = null;
    }
  };
}
