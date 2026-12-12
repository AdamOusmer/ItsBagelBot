// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { fillBolotas } from '@bagel/ui/lib/enhance/bolota';
import { boardHref, cleanQuery } from '#lib/leaderboard-board';

const DEBOUNCE_MS = 250;

let pending: AbortController | undefined;

function swapBoard(html: string): void {
  const next = new DOMParser().parseFromString(html, 'text/html').querySelector('[data-board]');
  const current = document.querySelector('[data-board]');
  if (!next || !current) return;
  current.replaceWith(next);
  fillBolotas(next);
  localizeTimes();
}

async function show(query: string): Promise<void> {
  const href = boardHref(query, location.pathname);
  pending?.abort();
  const request = new AbortController();
  pending = request;
  try {
    const res = await fetch(href, { headers: { accept: 'text/html' }, signal: request.signal });
    if (!res.ok) throw new Error(`Leaderboard search failed: ${res.status}`);
    const html = await res.text();
    if (request.signal.aborted) return;
    swapBoard(html);
    history.replaceState(history.state, '', href);
  } catch {
    if (!request.signal.aborted) location.assign(href);
  }
}

function changed(query: string): boolean {
  const params = new URLSearchParams(location.search);
  return query !== cleanQuery(params.get('q')) || params.has('page');
}

function debounced(input: HTMLInputElement): () => void {
  let timer = 0;
  return () => {
    pending?.abort();
    window.clearTimeout(timer);
    timer = window.setTimeout(() => {
      const query = cleanQuery(input.value);
      if (changed(query)) void show(query);
    }, DEBOUNCE_MS);
  };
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
  input.addEventListener('input', debounced(input));
  form.addEventListener('submit', (event) => {
    event.preventDefault();
    void show(cleanQuery(input.value));
  });
}
