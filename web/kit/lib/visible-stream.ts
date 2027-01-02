// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const HIDDEN_GRACE_MS = 30_000;
export const IDLE_MS = 15 * 60_000;

const RECONNECT_GRACE_MS = 10_000;
const REOPEN_MS = 30_000;
const ACTIVITY = ['pointerdown', 'pointermove', 'keydown', 'wheel', 'touchstart', 'focus'];

type Listen = Pick<EventTarget, 'addEventListener' | 'removeEventListener'>;

export interface StreamHost {
  doc: Listen & { readonly hidden: boolean };
  win: Listen;
  connect(url: string): EventSource;
}

const browserHost = (): StreamHost => ({
  doc: document,
  win: window,
  connect: (url) => new EventSource(url)
});

export function reconnectNotice(show: (reconnecting: boolean) => void) {
  let timer: ReturnType<typeof setTimeout> | undefined;
  return {
    lost: () => {
      timer ??= setTimeout(() => show(true), RECONNECT_GRACE_MS);
    },
    restored: () => {
      clearTimeout(timer);
      timer = undefined;
      show(false);
    }
  };
}

export function reopeningEventSource(connect: () => EventSource): () => void {
  let es: EventSource;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const open = () => {
    es = connect();
    es.addEventListener('error', () => {
      if (es.readyState === es.CLOSED) timer = setTimeout(open, REOPEN_MS);
    });
  };
  open();
  return () => {
    clearTimeout(timer);
    es.close();
  };
}

export function visibleEventSource(
  url: string,
  attach: (es: EventSource, reopened: boolean) => void,
  host: StreamHost = browserHost()
): () => void {
  let stop: (() => void) | null = null;
  let opened = false;
  let hiddenTimer: ReturnType<typeof setTimeout> | undefined;
  let idleTimer: ReturnType<typeof setTimeout> | undefined;
  let lastInput = 0;

  const connect = () => {
    const es = host.connect(url);
    attach(es, opened);
    opened = true;
    return es;
  };
  const open = () => {
    stop ??= reopeningEventSource(connect);
  };
  const close = () => {
    clearTimeout(hiddenTimer);
    hiddenTimer = undefined;
    stop?.();
    stop = null;
  };
  const checkIdle = () => {
    const quiet = performance.now() - lastInput;
    if (quiet < IDLE_MS) {
      idleTimer = setTimeout(checkIdle, IDLE_MS - quiet);
      return;
    }
    idleTimer = undefined;
    close();
  };
  const wake = () => {
    if (host.doc.hidden) return;
    lastInput = performance.now();
    clearTimeout(hiddenTimer);
    hiddenTimer = undefined;
    idleTimer ??= setTimeout(checkIdle, IDLE_MS);
    open();
  };
  const onVisibility = () => {
    if (!host.doc.hidden) return wake();
    if (stop) hiddenTimer ??= setTimeout(close, HIDDEN_GRACE_MS);
  };

  host.doc.addEventListener('visibilitychange', onVisibility);
  host.win.addEventListener('pagehide', close);
  host.win.addEventListener('pageshow', wake);
  for (const type of ACTIVITY) host.win.addEventListener(type, wake, { passive: true });
  wake();

  return () => {
    host.doc.removeEventListener('visibilitychange', onVisibility);
    host.win.removeEventListener('pagehide', close);
    host.win.removeEventListener('pageshow', wake);
    for (const type of ACTIVITY) host.win.removeEventListener(type, wake);
    clearTimeout(idleTimer);
    close();
  };
}
