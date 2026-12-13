// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { createTypeahead, type Typeahead } from './select';

const ITEMS = '[role="menuitem"]';
const MOVE_KEYS = ['ArrowDown', 'ArrowUp', 'Home', 'End'];

const isEnabled = (item: HTMLElement) =>
  item.getAttribute('aria-disabled') !== 'true' && !(item as HTMLButtonElement).disabled;

const labelOf = (item: HTMLElement) => ({ value: '', label: item.textContent?.trim() ?? '' });

function target(items: HTMLElement[], key: string, from: number): HTMLElement | undefined {
  const last = items.length - 1;
  if (key === 'Home') return items[0];
  if (key === 'End') return items[last];
  if (key === 'ArrowDown') return items[from >= last ? 0 : from + 1];
  return items[from <= 0 ? last : from - 1];
}

function nextItem(items: HTMLElement[], event: KeyboardEvent, from: number, typeahead: Typeahead) {
  if (MOVE_KEYS.includes(event.key)) return target(items, event.key, from);
  if (!typeahead.accepts(event)) return undefined;
  return items[typeahead.find(items.map(labelOf), from, event.key)];
}

export function menuKeys(node: HTMLElement, onTab: () => void) {
  const typeahead = createTypeahead();
  const items = () => [...node.querySelectorAll<HTMLElement>(ITEMS)].filter(isEnabled);
  items()[0]?.focus();

  function onKeydown(event: KeyboardEvent) {
    if (event.key === 'Tab') return onTab();
    const list = items();
    const next = nextItem(list, event, list.indexOf(document.activeElement as HTMLElement), typeahead);
    if (!next) return;
    event.preventDefault();
    next.focus();
  }

  node.addEventListener('keydown', onKeydown);
  return { destroy: () => node.removeEventListener('keydown', onKeydown) };
}

export function menuTriggerKey(event: KeyboardEvent, open: () => void): void {
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
  event.preventDefault();
  const trigger = event.currentTarget as HTMLElement;
  const edge = event.key === 'ArrowDown' ? 0 : -1;
  open();
  requestAnimationFrame(() => {
    const menu = document.getElementById(trigger.getAttribute('aria-controls') ?? '');
    const list = [...(menu?.querySelectorAll<HTMLElement>(ITEMS) ?? [])].filter(isEnabled);
    list.at(edge)?.focus();
  });
}
