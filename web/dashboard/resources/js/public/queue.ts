// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { fillBolotas } from '@bagel/ui/lib/enhance/bolota';
import { livePoll } from '@bagel/ui/lib/live-poll';
import { parseSnapshot, waitedSeconds } from '#lib/queue-snapshot';
import { parseSongSnapshot } from '#lib/songqueue-snapshot';
import { waitLabeler } from '#lib/wait-label';
import { fetchJson, fillText, pageConfig, setText, slot } from './config';

const POLL_MS = 3000;
const CLOCK_MS = 5000;
const MIN_SHARE = 0.04;

interface Texts {
  justJoined: string;
  degraded: string;
  degradedTitle: string;
  moreNote: string;
  emptyTitle: string;
  emptyBody: string;
  noMatchTitle: string;
  noMatchBody: string;
  statusOpen: string;
  statusClosed: string;
  statusUnknown: string;
  nobody: string;
}

interface Config {
  locale: string;
  kind: 'queue' | 'song';
  snapshot: unknown;
  texts: Texts;
}

interface Row {
  key: string;
  name: string;
  href: string;
  detail: string;
  face: string;
  search: string;
  joinedAt: number;
}

interface Spot {
  position: number;
  waited: number;
  longest: number;
}

interface View {
  at: number;
  open: boolean;
  degraded: boolean;
  total: number;
  rows: Row[];
  current: Row | null;
}

function songRow(song: { title: string; artists: string; requester: string; joinedAt: number; href: string }, key: string, login: string): Row {
  const face = song.requester || login;
  const detail = [song.artists, song.requester].filter(Boolean).join(' · ');
  const search = `${song.title} ${song.artists} ${song.requester}`.toLowerCase();
  return { key, name: song.title, href: song.href, detail, face, search, joinedAt: song.joinedAt };
}

function queueView(raw: unknown): View | null {
  const snap = parseSnapshot(raw);
  if (!snap) return null;
  const rows = snap.entries.map((e) => ({ key: e.login, name: e.login, href: '', detail: '', face: e.login, search: e.login.toLowerCase(), joinedAt: e.joinedAt }));
  return { at: snap.at, open: snap.open, degraded: snap.degraded, total: snap.total, rows, current: rows[0] ?? null };
}

function songView(raw: unknown, login: string): View | null {
  const snap = parseSongSnapshot(raw);
  if (!snap) return null;
  const rows = snap.up.map((song, i) => songRow(song, String(i), login));
  const current = snap.current ? songRow(snap.current, 'current', login) : null;
  return { at: snap.at, open: snap.open, degraded: snap.degraded, total: snap.total, rows, current };
}

function setLink(el: HTMLElement | null, href: string): void {
  if (!el) return;
  if (!href) {
    el.removeAttribute('href');
    el.removeAttribute('target');
    el.removeAttribute('rel');
    return;
  }
  el.setAttribute('href', href);
  el.setAttribute('target', '_blank');
  el.setAttribute('rel', 'noopener noreferrer');
}

class Board {
  private view: View;
  private trouble: boolean;
  private nowMs: number;
  private clockOffset: number;
  private needle = '';
  private readonly rows = new Map<string, HTMLElement>();
  private readonly wait: (seconds: number) => string;
  private readonly count: Intl.NumberFormat;

  constructor(
    private readonly root: HTMLElement,
    private readonly config: Config,
    initial: View
  ) {
    this.view = initial;
    this.trouble = initial.degraded;
    this.nowMs = initial.at;
    this.clockOffset = initial.at - Date.now();
    this.wait = waitLabeler({ locale: config.locale, justJoined: config.texts.justJoined });
    this.count = new Intl.NumberFormat(config.locale, { maximumFractionDigits: 0 });
    for (const el of root.querySelectorAll<HTMLElement>('[data-board-table] > [data-key]')) {
      this.rows.set(el.dataset.key ?? '', el);
    }
  }

  start(): void {
    this.bindSearch();
    setInterval(() => {
      if (document.hidden) return;
      this.nowMs = Date.now() + this.clockOffset;
      this.render();
    }, CLOCK_MS);
    livePoll(() => this.poll(), { firstDelayMs: POLL_MS, delayMs: () => POLL_MS, timeoutMs: Infinity, refreshOnVisible: true });
  }

  private parse(raw: unknown): View | null {
    return this.config.kind === 'song' ? songView(raw, this.root.dataset.login ?? '') : queueView(raw);
  }

  private async poll(): Promise<boolean> {
    if (document.hidden) return false;
    try {
      this.apply(await fetchJson(this.root.dataset.pollUrl ?? ''));
    } catch {
      this.apply(null);
    }
    return false;
  }

  private apply(raw: unknown): void {
    const next = this.parse(raw);
    this.trouble = !next || next.degraded;
    if (next && !next.degraded) {
      this.clockOffset = Math.max(this.clockOffset, next.at - Date.now());
      this.view = next;
      this.nowMs = Date.now() + this.clockOffset;
    }
    this.render();
  }

  private bindSearch(): void {
    const input = this.root.querySelector<HTMLInputElement>('[data-board-search] input[name="q"]');
    const form = this.root.querySelector<HTMLFormElement>('[data-board-search]');
    form?.addEventListener('submit', (event) => event.preventDefault());
    input?.addEventListener('input', () => {
      this.needle = input.value.trim().toLowerCase();
      this.render();
    });
  }

  private waits(): number[] {
    return this.view.rows.map((row) => waitedSeconds(row, this.nowMs));
  }

  private render(): void {
    const waits = this.waits();
    this.renderSpots(waits);
    this.renderRows(waits);
    this.renderStatus();
  }

  private renderSpots(waits: number[]): void {
    const { texts } = this.config;
    const { current } = this.view;
    setText(this.root, 'next-value', current?.name ?? texts.nobody);
    setLink(slot(this.root, 'next-link'), current?.href ?? '');
    setText(this.root, 'next-meta', current ? this.nextMeta(current, waits) : texts.emptyTitle);
    const face = slot<HTMLElement>(this.root, 'next-face');
    if (face) this.setFace(face, current?.face ?? null);
    this.renderCount();
  }

  private statusText(): string {
    const { texts } = this.config;
    const { open, degraded } = this.view;
    if (degraded) return texts.statusUnknown;
    return open ? texts.statusOpen : texts.statusClosed;
  }

  private renderCount(): void {
    const { open, degraded, total } = this.view;
    setText(this.root, 'count-value', this.count.format(total));
    setText(this.root, 'count-status', this.statusText());
    slot(this.root, 'count-dot')?.classList.toggle('qp-dot--open', open && !degraded);
  }

  private nextMeta(current: Row, waits: number[]): string {
    return this.config.kind === 'song' ? current.detail : this.wait(waits[0] ?? 0);
  }

  private setFace(face: HTMLElement, name: string | null): void {
    face.hidden = name === null;
    if (name !== null && face.dataset.bolota !== name) {
      face.dataset.bolota = name;
      fillBolotas(face.parentElement ?? this.root);
    }
  }

  private visible(): Map<string, number> {
    const shown = new Map<string, number>();
    this.view.rows.forEach((row, index) => {
      if (!this.needle || row.search.includes(this.needle)) shown.set(row.key, index);
    });
    return shown;
  }

  private renderRows(waits: number[]): void {
    const table = this.root.querySelector<HTMLElement>('[data-board-table]');
    const template = this.root.querySelector<HTMLTemplateElement>('template[data-row-template]');
    if (!table || !template) return;
    const shown = this.visible();
    const longest = waits.reduce((max, wait) => Math.max(max, wait), 1);
    this.removeHidden(shown);
    let next = table.querySelector('[data-key]');
    for (const index of shown.values()) {
      const row = this.view.rows[index];
      const el = this.renderRow(template, row, { position: index + 1, waited: waits[index], longest });
      if (el !== next) table.insertBefore(el, next);
      next = el.nextElementSibling;
    }
    table.hidden = shown.size === 0;
    this.renderEmpty(shown.size === 0);
    fillBolotas(table);
  }

  private removeHidden(shown: ReadonlyMap<string, number>): void {
    for (const [key, el] of this.rows) {
      if (shown.has(key)) continue;
      el.remove();
      this.rows.delete(key);
    }
  }

  private rowElement(template: HTMLTemplateElement, key: string): HTMLElement {
    const known = this.rows.get(key);
    if (known) return known;
    const el = (template.content.firstElementChild as HTMLElement).cloneNode(true) as HTMLElement;
    el.dataset.key = key;
    this.rows.set(key, el);
    return el;
  }

  private renderRow(template: HTMLTemplateElement, row: Row, spot: Spot): HTMLElement {
    const { position, waited, longest } = spot;
    const el = this.rowElement(template, row.key);
    el.classList.toggle('qp-row--next', position === 1);
    el.style.setProperty('--share', String(Math.max(MIN_SHARE, waited / longest)));
    setText(el, 'rank', String(position));
    setText(el, 'name', row.name);
    setLink(slot(el, 'name'), row.href);
    setText(el, 'detail', row.detail);
    setText(el, 'wait', this.wait(waited));
    const face = slot<HTMLElement>(el, 'face');
    if (face && face.dataset.bolota !== row.face) face.dataset.bolota = row.face;
    return el;
  }

  private renderEmpty(none: boolean): void {
    const { texts } = this.config;
    const empty = this.root.querySelector<HTMLElement>('[data-board-empty]');
    if (!empty) return;
    empty.hidden = !none;
    const matching = !this.trouble && this.needle !== '' && this.view.rows.length > 0;
    setText(empty, 'empty-title', matching ? texts.noMatchTitle : this.trouble ? texts.degradedTitle : texts.emptyTitle);
    setText(empty, 'empty-body', matching ? texts.noMatchBody : this.trouble ? texts.degraded : texts.emptyBody);
  }

  private renderStatus(): void {
    const { texts } = this.config;
    const shown = this.view.rows.length;
    const more = this.view.total > shown;
    const line = this.trouble
      ? texts.degraded
      : more
        ? fillText(texts.moreNote, { shown: this.count.format(shown), total: this.count.format(this.view.total) })
        : '';
    setText(this.root, 'status-line', line);
  }
}

export function mount(): void {
  const root = document.querySelector<HTMLElement>('[data-queue-board]');
  const config = pageConfig<Config>();
  if (!root || !config) return;
  const initial = config.kind === 'song' ? songView(config.snapshot, root.dataset.login ?? '') : queueView(config.snapshot);
  if (!initial) return;
  new Board(root, config, initial).start();
}
