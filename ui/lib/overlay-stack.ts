// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const MOBILE_QUERY = '(max-width: 639px)';

let seq = 0;
const FIRST_LAYER = 200;
const stack: { id: number; zIndex: number }[] = [];

export function pushOverlay(): number {
  const id = ++seq;
  const top = stack.at(-1);
  stack.push({ id, zIndex: top ? top.zIndex + 1 : FIRST_LAYER });
  applyLock();
  return id;
}

export function removeOverlay(id: number): void {
  const i = stack.findIndex((layer) => layer.id === id);
  if (i >= 0) stack.splice(i, 1);
  applyLock();
}

export function isTopmost(id: number | undefined): boolean {
  return stack.at(-1)?.id === id;
}

export function claimEscape(event: KeyboardEvent, id?: number): boolean {
  if (event.key !== 'Escape' || event.defaultPrevented) return false;
  if (!isTopmost(id)) return false;
  event.preventDefault();
  return true;
}

export function overlayZIndex(id: number): number {
  return stack.findLast((layer) => layer.id === id)?.zIndex ?? FIRST_LAYER;
}

let locked = false;
let prevOverflow = '';
const inerted: Element[] = [];
const shells = new WeakSet<Element>();

export function registerOverlayShell(node: Element): () => void {
  shells.add(node);
  const at = inerted.indexOf(node);
  if (at >= 0) {
    node.removeAttribute('inert');
    inerted.splice(at, 1);
  }
  return () => {
    shells.delete(node);
  };
}

export function overlayShell(node: HTMLElement) {
  return { destroy: registerOverlayShell(node) };
}

function acquireLock(): void {
  prevOverflow = document.body.style.overflow;
  document.body.style.overflow = 'hidden';
  (window as unknown as { __lenis?: { stop(): void } }).__lenis?.stop();
  for (const child of Array.from(document.body.children)) {
    if (shells.has(child)) continue;
    child.setAttribute('inert', '');
    inerted.push(child);
  }
  locked = true;
}

function releaseLock(): void {
  document.body.style.overflow = prevOverflow;
  (window as unknown as { __lenis?: { start(): void } }).__lenis?.start();
  for (const el of inerted) el.removeAttribute('inert');
  inerted.length = 0;
  locked = false;
}

function applyLock(): void {
  if (typeof document === 'undefined') return;
  const shouldLock = stack.length > 0;
  if (shouldLock && !locked) acquireLock();
  else if (!shouldLock && locked) releaseLock();
}

export function portal(node: HTMLElement, target: HTMLElement = document.body) {
  target.appendChild(node);
  return {
    destroy() {
      node.parentNode?.removeChild(node);
    }
  };
}

// Portalled child pickers are still owned by the panel containing their trigger.
// Track that relationship so pointer and scroll dismissal can follow it even
// though the child's DOM has moved to a separate body subtree.
const overlayAnchors = new WeakMap<HTMLElement, HTMLElement>();

export function registerOverlayAnchor(panel: HTMLElement, anchor: HTMLElement): () => void {
  overlayAnchors.set(panel, anchor);
  return () => {
    if (overlayAnchors.get(panel) === anchor) overlayAnchors.delete(panel);
  };
}

/** Find the trigger that owns the nearest registered portal ancestor. */
function owningOverlayAnchor(target: Node): HTMLElement | null {
  let element = target.nodeType === 1 ? target as HTMLElement : target.parentElement;
  while (element) {
    const anchor = overlayAnchors.get(element);
    if (anchor) return anchor;
    element = element.parentElement;
  }
  return null;
}

export function overlayContains(panel: HTMLElement, target: Node | null): boolean {
  const visited = new Set<Node>();
  let current = target;
  while (current && !visited.has(current)) {
    if (panel.contains(current)) return true;
    visited.add(current);
    current = owningOverlayAnchor(current);
  }
  return false;
}

export function wirePopupAnchor(anchor: HTMLElement, open: boolean, panelId: string): () => void {
  const owned: string[] = [];
  const set = (name: string, value: string) => {
    if (anchor.hasAttribute(name)) return;
    anchor.setAttribute(name, value);
    owned.push(name);
  };
  set('aria-haspopup', 'dialog');
  set('aria-expanded', String(open));
  if (open) set('aria-controls', panelId);
  return () => owned.forEach((name) => anchor.removeAttribute(name));
}

export function focusWithin(container: HTMLElement): void {
  const target = container.querySelector<HTMLElement>(FOCUSABLE) ?? container;
  target.focus({ preventScroll: true });
}

export const FOCUSABLE =
  'a[href], button:not([disabled]), textarea:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])';

export function isRendered(el: HTMLElement): boolean {
  return el.checkVisibility?.() ?? el.getClientRects().length > 0;
}

export function focusAfterPaint(target: () => HTMLElement | null): () => void {
  let frame = requestAnimationFrame(() => {
    frame = requestAnimationFrame(() => target()?.focus());
  });
  return () => cancelAnimationFrame(frame);
}

function cycleFocus(event: KeyboardEvent, node: HTMLElement, items: HTMLElement[]) {
  if (!items.length) return event.preventDefault();
  const first = items[0];
  const last = items[items.length - 1];
  const active = document.activeElement;
  const boundary = event.shiftKey ? first : last;
  if (active !== boundary && node.contains(active)) return;
  event.preventDefault();
  (event.shiftKey ? last : first).focus();
}

export function trapFocus(node: HTMLElement) {
  const opener = document.activeElement as HTMLElement | null;

  const visible = (el: HTMLElement) => el === document.activeElement || isRendered(el);
  const items = () => Array.from(node.querySelectorAll<HTMLElement>(FOCUSABLE)).filter(visible);

  const cancelFocus = focusAfterPaint(() => node.contains(document.activeElement) ? null : items()[0] ?? node);

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Tab') cycleFocus(e, node, items());
  }
  node.addEventListener('keydown', onKeydown);

  return {
    destroy() {
      cancelFocus();
      node.removeEventListener('keydown', onKeydown);
      if (opener && document.contains(opener)) opener.focus();
    }
  };
}
