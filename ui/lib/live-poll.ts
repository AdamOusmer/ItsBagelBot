// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type PollReason = 'timer' | 'visible' | 'signal';

export type LivePollOptions = {
  firstDelayMs: number;
  delayMs: (elapsedMs: number) => number;
  timeoutMs: number;
  onDone?: () => void;
  now?: () => number;
  hiddenDelayMs?: number;
  refreshOnVisible?: boolean;
  refreshOn?: EventTarget;
};

const NOOP = () => {};

function pageHidden(): boolean {
  return typeof document !== 'undefined' && document.hidden;
}

function watchVisibility(onVisible: (() => void) | null): () => void {
  if (!onVisible || typeof document === 'undefined') return NOOP;
  document.addEventListener('visibilitychange', onVisible);
  return () => document.removeEventListener('visibilitychange', onVisible);
}

function nextDelay(opts: LivePollOptions, elapsedMs: number): number {
  if (opts.hiddenDelayMs !== undefined && pageHidden()) return opts.hiddenDelayMs;
  return opts.delayMs(elapsedMs);
}

export function livePoll(
  tick: (elapsedMs: number, reason: PollReason) => Promise<boolean>,
  opts: LivePollOptions
): () => void {
  const clock = opts.now ?? Date.now;
  const started = clock();
  let timer: ReturnType<typeof setTimeout> | null = null;
  let live = true;
  let inFlight = false;
  let pending = false;

  const clearTimer = () => {
    if (timer) clearTimeout(timer);
    timer = null;
  };

  const finish = () => {
    if (!live) return;
    live = false;
    clearTimer();
    stopWatching();
    opts.refreshOn?.removeEventListener('refresh', trigger);
    opts.onDone?.();
  };

  const run = async (reason: PollReason = 'timer') => {
    timer = null;
    inFlight = true;
    let settled: boolean;
    try {
      settled = await tick(clock() - started, reason);
    } finally {
      inFlight = false;
    }
    if (!live) return;
    const elapsed = clock() - started;
    if (settled || elapsed >= opts.timeoutMs) return finish();
    if (pending && !pageHidden()) {
      pending = false;
      return void run('signal');
    }
    pending = false;
    timer = setTimeout(run, nextDelay(opts, elapsed));
  };

  const canRefresh = () => live && !inFlight && !pageHidden();

  const refresh = () => {
    if (!canRefresh()) return;
    clearTimer();
    void run('visible');
  };

  const trigger = () => {
    if (!live || pageHidden()) return;
    if (inFlight) {
      pending = true;
      return;
    }
    clearTimer();
    void run('signal');
  };

  opts.refreshOn?.addEventListener('refresh', trigger);
  const stopWatching = watchVisibility(opts.refreshOnVisible ? refresh : null);
  timer = setTimeout(run, opts.firstDelayMs);
  return finish;
}
