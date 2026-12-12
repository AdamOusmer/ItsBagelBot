// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { fillBolotas } from '@bagel/ui/lib/enhance/bolota';
import { boardHref, cleanQuery } from '#lib/leaderboard-board';

const DEBOUNCE_MS = 250;

let pending: { query: string; controller: AbortController } | undefined;

function swapBoard(html: string): void {
  const next = new DOMParser().parseFromString(html, 'text/html').querySelector('[data-board]');
  const current = document.querySelector('[data-board]');
  if (!next || !current) throw new Error('Missing leaderboard results');
  current.replaceWith(next);
  fillBolotas(next);
  localizeTimes();
}

async function loadBoard(href: string, signal: AbortSignal): Promise<string> {
  const res = await fetch(href, { headers: { accept: 'text/html' }, signal });
  if (!res.ok) throw new Error(`Leaderboard search failed: ${res.status}`);
  return res.text();
}

async function show(query: string): Promise<void> {
  if (pending?.query === query) return;
  const href = boardHref(query, location.pathname);
  pending?.controller.abort();
  const request = new AbortController();
  const search = { query, controller: request };
  pending = search;
  try {
    const html = await loadBoard(href, request.signal);
    if (request.signal.aborted) return;
    swapBoard(html);
    history.replaceState(history.state, '', href);
  } catch {
    if (!request.signal.aborted) location.assign(href);
  } finally {
    if (pending === search) pending = undefined;
  }
}

function changed(query: string): boolean {
  const params = new URLSearchParams(location.search);
  return query !== cleanQuery(params.get('q')) || params.has('page');
}

function localizeTimes(): void {
  const locale = document.documentElement.lang;
  const clock = new Intl.DateTimeFormat(locale, { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });
  const won = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' });
  document.querySelectorAll<HTMLTimeElement>('time[datetime]').forEach((time) => {
    const format = time.hasAttribute('data-paused-at') ? clock : won;
    time.textContent = format.format(new Date(time.dateTime));
  });
}

export function mount(): void {
  localizeTimes();
  const form = document.querySelector<HTMLFormElement>('[data-board-search]');
  const input = form?.querySelector<HTMLInputElement>('input[name="q"]');
  if (!form || !input) return;
  let timer = 0;
  input.addEventListener('input', () => {
    const query = cleanQuery(input.value);
    if (pending?.query !== query) pending?.controller.abort();
    window.clearTimeout(timer);
    if (changed(query)) timer = window.setTimeout(() => void show(query), DEBOUNCE_MS);
  });
  form.addEventListener('submit', (event) => {
    event.preventDefault();
    window.clearTimeout(timer);
    void show(cleanQuery(input.value));
  });
}
