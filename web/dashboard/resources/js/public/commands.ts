// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { enhanceCopySurface } from '@bagel/ui/lib/enhance/copy-surface';
import { enhanceSegmentedControl } from '@bagel/ui/lib/enhance/segmented-control';
import { mountGlide } from '@bagel/ui/lib/glide';
import { prefersReducedMotion } from '@bagel/ui/lib/motion-query';
import { mountScrollSpy } from '@bagel/ui/lib/scroll-spy';
import { fillText, pageConfig } from './config';

interface Config {
  headings: Record<string, string>;
  noMatches: string;
}

interface State {
  query: string;
  filter: string;
}

const state: State = { query: '', filter: 'all' };

function rowVisible(row: HTMLElement): boolean {
  const inScope = state.filter === 'all' || row.dataset.kind === state.filter;
  return inScope && (!state.query || (row.dataset.search ?? '').includes(state.query));
}

function applyGroup(group: HTMLElement): number {
  const rows = Array.from(group.querySelectorAll<HTMLElement>('[data-row]'));
  let shown = 0;
  for (const row of rows) {
    const on = rowVisible(row);
    row.hidden = !on;
    if (on) shown++;
  }
  group.hidden = shown === 0;
  const count = group.querySelector('[data-group-count]');
  if (count) count.textContent = String(shown);
  return shown;
}

function applyEmpty(total: number, hasAny: boolean, config: Config): void {
  const none = document.querySelector<HTMLElement>('[data-empty="none"]');
  const match = document.querySelector<HTMLElement>('[data-empty="match"]');
  if (none) none.hidden = total > 0 || hasAny;
  if (match) match.hidden = total > 0 || !hasAny;
  const title = match?.querySelector('[data-field="empty-title"]');
  if (title) title.textContent = fillText(config.noMatches, { query: state.query });
}

function apply(config: Config): void {
  const groups = Array.from(document.querySelectorAll<HTMLElement>('[data-group]'));
  const total = groups.reduce((sum, group) => sum + applyGroup(group), 0);
  const heading = document.querySelector('[data-list-heading]');
  if (heading) heading.textContent = `${config.headings[state.filter]} · ${total}`;
  applyEmpty(total, document.querySelector('[data-row]') !== null, config);
}

function bindFilters(config: Config): void {
  const input = document.querySelector<HTMLInputElement>('input[data-commands-search]');
  input?.addEventListener('input', () => {
    state.query = input.value.trim().toLowerCase();
    apply(config);
  });
  document.querySelector('[data-commands-filter]')?.addEventListener('click', (event) => {
    const button = (event.target as Element).closest<HTMLButtonElement>('button[role="radio"]');
    if (!button) return;
    state.filter = button.value;
    apply(config);
  });
}

function scrollBehavior(): ScrollBehavior {
  return prefersReducedMotion() ? 'auto' : 'smooth';
}

function jumpTo(key: string, config: Config): void {
  const target = document.getElementById(`group-${key}`);
  if (!target || target.hidden) {
    state.query = '';
    state.filter = 'all';
    resetControls();
    apply(config);
  }
  document.getElementById(`group-${key}`)?.scrollIntoView({ behavior: scrollBehavior(), block: 'start' });
}

function resetControls(): void {
  const input = document.querySelector<HTMLInputElement>('input[data-commands-search]');
  if (input) input.value = '';
  const all = document.querySelector<HTMLButtonElement>('[data-commands-filter] button[value="all"]');
  all?.click();
}

function contains(box: DOMRect, item: DOMRect): boolean {
  return item.top >= box.top && item.bottom <= box.bottom;
}

function keepModuleVisible(side: HTMLElement | null): void {
  if (!side) return;
  const lit = side.querySelector<HTMLElement>('.mod.is-pressed');
  if (!lit) return;
  if (side.scrollHeight <= side.clientHeight) return;
  const box = side.getBoundingClientRect();
  const item = lit.getBoundingClientRect();
  if (contains(box, item)) return;
  side.scrollTo({ top: side.scrollTop + item.top - box.top - box.height / 3, behavior: scrollBehavior() });
}

function syncPressed(mods: HTMLElement): void {
  mods.querySelectorAll<HTMLButtonElement>('button.mod').forEach((button) => {
    const pressed = String(button.classList.contains('is-pressed'));
    if (button.getAttribute('aria-pressed') !== pressed) button.setAttribute('aria-pressed', pressed);
  });
}

function bindModules(config: Config): void {
  const mods = document.querySelector<HTMLElement>('[data-mods]');
  const side = document.querySelector<HTMLElement>('[data-commands-side]');
  if (!mods) return;
  mountGlide(mods, { observe: mods, selector: '.mod.is-pressed', watch: true });
  const links = new Map<string, HTMLElement>();
  mods.querySelectorAll<HTMLButtonElement>('button[data-group-target]').forEach((button) => {
    const key = button.dataset.groupTarget ?? '';
    links.set(`group-${key}`, button);
    button.addEventListener('click', () => jumpTo(key, config));
  });
  const sections = Array.from(document.querySelectorAll<HTMLElement>('[data-group]'));
  mountScrollSpy(sections, links, { activeClass: 'is-pressed' });
  syncPressed(mods);
  new MutationObserver(() => {
    syncPressed(mods);
    keepModuleVisible(side);
  }).observe(mods, { subtree: true, attributes: true, attributeFilter: ['class'] });
}

export function mount(): void {
  const config = pageConfig<Config>();
  enhanceCopySurface();
  enhanceSegmentedControl();
  if (!config) return;
  bindFilters(config);
  bindModules(config);
}
