// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { prefersReducedMotion } from '@bagel/ui/lib/motion-query';
import { watchOnstage } from '@bagel/ui/lib/offstage';

function sourceFor(src: string): string {
  return prefersReducedMotion() && !src.includes('&catalog=1') ? src + '&catalog=1' : src;
}

export function previewFrame(frame: HTMLIFrameElement, src: string) {
  let url = sourceFor(src);
  let shown = false;

  function post() {
    frame.contentWindow?.postMessage({ type: 'preview-visibility', visible: shown }, new URL(url, location.href).origin);
  }

  function show(visible: boolean) {
    shown = visible;
    if (frame.hasAttribute('src')) post();
    else if (visible) frame.src = url;
  }

  const stop = watchOnstage(frame, show);
  frame.addEventListener('load', post);

  return {
    update(next: string) {
      const source = sourceFor(next);
      const changed = source !== url;
      url = source;
      if (changed && frame.hasAttribute('src')) frame.src = url;
    },
    destroy() {
      stop();
      frame.removeEventListener('load', post);
    }
  };
}
