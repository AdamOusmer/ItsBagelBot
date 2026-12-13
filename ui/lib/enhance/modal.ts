// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { isTopmost, overlayIndex, portal, pushOverlay, registerOverlayShell, removeOverlay, trapFocus } from '../overlay-stack';

function isBusy(root: HTMLElement): boolean {
  return root.getAttribute('aria-busy') === 'true';
}

function isBackdrop(event: Event): boolean {
  return Boolean((event.target as Element | null)?.closest('.bb-modal__backdrop'));
}

function show(root: HTMLElement): () => void {
  if (root.parentElement !== document.body) portal(root);
  const unshell = registerOverlayShell(root);
  const id = pushOverlay();
  root.style.zIndex = String(200 + overlayIndex(id) * 10);
  const trap = trapFocus(root.querySelector<HTMLElement>('.bb-modal__card') ?? root);

  const tryClose = () => {
    if (!isBusy(root)) root.hidden = true;
  };
  const onKeydown = (event: KeyboardEvent) => {
    if (event.key !== 'Escape' || !isTopmost(id)) return;
    event.preventDefault();
    tryClose();
  };
  const onClick = (event: Event) => {
    if (isBackdrop(event)) tryClose();
  };
  document.addEventListener('keydown', onKeydown);
  root.addEventListener('click', onClick);

  return () => {
    document.removeEventListener('keydown', onKeydown);
    root.removeEventListener('click', onClick);
    removeOverlay(id);
    trap.destroy();
    unshell();
    root.dispatchEvent(new Event('close'));
  };
}

function mountModal(root: HTMLElement): () => void {
  let hide: (() => void) | null = null;

  function sync() {
    if (root.hidden) {
      hide?.();
      hide = null;
    } else if (!hide) hide = show(root);
  }

  new MutationObserver(sync).observe(root, { attributes: true, attributeFilter: ['hidden'] });
  return () => {
    root.hidden = true;
    sync();
  };
}

export function enhanceModal(): void {
  const mounted = new WeakSet<Element>();
  const closers = new Set<() => void>();

  function mountAll(): void {
    for (const root of document.querySelectorAll<HTMLElement>('.bb-modal[hidden]')) {
      if (mounted.has(root)) continue;
      mounted.add(root);
      closers.add(mountModal(root));
    }
  }

  function closeAll(): void {
    for (const close of closers) close();
    closers.clear();
  }

  mountAll();
  document.addEventListener('astro:page-load', mountAll);
  document.addEventListener('astro:before-swap', closeAll);
}
