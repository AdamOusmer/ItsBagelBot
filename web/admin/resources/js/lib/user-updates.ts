// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { visibleEventSource } from '@bagel/kit/visible-stream';

export class UserUpdates extends EventTarget {
  private source?: EventSource;

  get connected() {
    return this.source?.readyState === 1;
  }

  listen() {
    if (typeof EventSource === 'undefined') return;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let last = 0;
    const queue = () => {
      if (timer || document.hidden) return;
      timer = setTimeout(() => {
        timer = undefined;
        last = Date.now();
        this.dispatchEvent(new Event('refresh'));
      }, Math.max(200, last + 2000 - Date.now()));
    };
    const stop = visibleEventSource('/overview/updates', (source) => {
      this.source = source;
      let ready = false;
      source.addEventListener('ready', () => { ready = true; queue(); });
      source.addEventListener('refresh', queue);
      source.addEventListener('error', () => {
        if (ready) queue();
        ready = false;
      });
    });
    return () => {
      clearTimeout(timer);
      stop();
      this.source = undefined;
    };
  }
}
