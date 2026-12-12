// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { FOCUSABLE } from './overlay-stack';

export const TOOLTIP_DISMISSED = 'is-dismissed';

function addToken(el: HTMLElement, name: string, token: string): () => void {
  const tokens = (el.getAttribute(name) ?? '').split(/\s+/).filter(Boolean);
  if (!tokens.includes(token)) el.setAttribute(name, [...tokens, token].join(' '));
  return () => {
    const rest = (el.getAttribute(name) ?? '').split(/\s+/).filter((t) => t && t !== token);
    if (rest.length) el.setAttribute(name, rest.join(' '));
    else el.removeAttribute(name);
  };
}

function describeTrigger(root: HTMLElement, bubble: HTMLElement): () => void {
  const trigger = root.querySelector<HTMLElement>(FOCUSABLE);
  return trigger && bubble.id ? addToken(trigger, 'aria-describedby', bubble.id) : () => {};
}

function dismiss(root: HTMLElement, event: KeyboardEvent) {
  if (event.key !== 'Escape' || root.classList.contains(TOOLTIP_DISMISSED)) return;
  if (root.closest('[inert]') || !root.matches(':hover, :focus-within')) return;
  event.stopImmediatePropagation();
  root.classList.add(TOOLTIP_DISMISSED);
}

function dismissal(root: HTMLElement) {
  const onKeydown = (event: KeyboardEvent) => dismiss(root, event);
  const watch = () => document.addEventListener('keydown', onKeydown, true);
  const reset = () => {
    document.removeEventListener('keydown', onKeydown, true);
    root.classList.remove(TOOLTIP_DISMISSED);
  };
  const onPointerLeave = () => {
    if (!root.matches(':focus-within')) reset();
  };
  const onFocusOut = (event: FocusEvent) => {
    if (!root.matches(':hover') && !root.contains(event.relatedTarget as Node | null)) reset();
  };
  if (root.matches(':hover, :focus-within')) watch();
  return { reset, watch, onPointerLeave, onFocusOut };
}

export function wireTooltip(root: HTMLElement, bubble: HTMLElement): () => void {
  const unlink = describeTrigger(root, bubble);
  const { reset, watch, onPointerLeave, onFocusOut } = dismissal(root);

  root.addEventListener('pointerenter', watch);
  root.addEventListener('focusin', watch);
  root.addEventListener('pointerleave', onPointerLeave);
  root.addEventListener('focusout', onFocusOut);
  return () => {
    root.removeEventListener('pointerenter', watch);
    root.removeEventListener('focusin', watch);
    root.removeEventListener('pointerleave', onPointerLeave);
    root.removeEventListener('focusout', onFocusOut);
    unlink();
    reset();
  };
}
