// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { fillBolotas } from '@bagel/ui/lib/enhance/bolota';
import { livePoll } from '@bagel/ui/lib/live-poll';
import { parseSnapshot, waitedSeconds } from '#lib/queue-snapshot';
import { parseSongSnapshot } from '#lib/songqueue-snapshot';
import { waitLabeler } from '#lib/wait-label';
import { fillText, pageConfig, setText, slot } from './config';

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
  playingNow?: string;
  playsIn?: string;
  playsNext?: string;
  drawNext?: string;
}

interface Config {
  locale: string;
  kind: 'queue' | 'song';
  snapshot: unknown;
  texts: Texts;
}

interface Row {
  key: string;
  rank: string;
  next: boolean;
  name: string;
  href: string;
  detail: string;
  face: string;
  search: string;
  joinedAt: number;
}

interface Spot {
  waited: number;
  longest: number;
}

interface View {
  at: number;
  open: boolean;
  degraded: boolean;
  total: number;
  random: boolean;
  shown: number;
  rows: Row[];
  current: Row | null;
}

type Login = string;

interface TurnCopy {
  turn: (wait?: number) => string;
  playingNow: string;
}

function songRow(song: { title: string; artists: string; requester: string; joinedAt: number; href: string }, index: number, login: Login): Row {
  const face = song.requester || login;
  const detail = [song.artists, song.requester].filter(Boolean).join(' · ');
  const search = `${song.title} ${song.artists} ${song.requester}`.toLowerCase();
  return { key: String(index), rank: String(index + 1), next: index === 0, name: song.title, href: song.href, detail, face, search, joinedAt: song.joinedAt };
}

function viewerRow(login: Login, spot: Pick<Row, 'key' | 'rank' | 'next' | 'detail' | 'joinedAt'>): Row {
  return { ...spot, name: login, href: '', face: login, search: login.toLowerCase() };
}

function queueView(raw: unknown, { turn, playingNow }: TurnCopy): View | null {
  const snap = parseSnapshot(raw);
  if (!snap) return null;
  const { open, degraded, total, random, at } = snap;
  const playing = snap.playing.map((login) => viewerRow(login, { key: `playing:${login}`, rank: '', next: false, detail: playingNow, joinedAt: 0 }));
  const waiting = snap.entries.map((e, i) =>
    viewerRow(e.login, { key: `waiting:${e.login}`, rank: random ? '' : String(i + 1), next: i === 0 && !random, detail: turn(e.wait), joinedAt: e.joinedAt })
  );
  return { at, open, degraded, total, random, shown: waiting.length, rows: [...playing, ...waiting], current: waiting[0] ?? null };
}

function songView(raw: unknown, login: Login): View | null {
  const snap = parseSongSnapshot(raw);
  if (!snap) return null;
  const rows = snap.up.map((song, i) => songRow(song, i, login));
  const current = snap.current ? songRow(snap.current, 0, login) : null;
  return { at: snap.at, open: snap.open, degraded: snap.degraded, total: snap.total, random: false, shown: rows.length, rows, current };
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
  private view!: View;
  private trouble = false;
  private nowMs = 0;
  private clockOffset = 0;
  private needle = '';
  private readonly rows = new Map<string, HTMLElement>();
  private readonly wait: (seconds: number) => string;
  private readonly count: Intl.NumberFormat;

  constructor(
    private readonly root: HTMLElement,
    private readonly config: Config
  ) {
    this.wait = waitLabeler({ locale: config.locale, justJoined: config.texts.justJoined });
    this.count = new Intl.NumberFormat(config.locale, { maximumFractionDigits: 0 });
    for (const el of root.querySelectorAll<HTMLElement>('[data-board-table] > [data-key]')) {
      this.rows.set(el.dataset.key ?? '', el);
    }
  }

  start(): void {
    const initial = this.parse(this.config.snapshot);
    if (!initial) return;
    this.view = initial;
    this.trouble = initial.degraded;
    this.nowMs = initial.at;
    this.clockOffset = initial.at - Date.now();
    this.bindSearch();
    setInterval(() => {
      this.nowMs = Date.now() + this.clockOffset;
      this.render();
    }, CLOCK_MS);
    livePoll(() => this.poll(), { firstDelayMs: POLL_MS, delayMs: () => POLL_MS, timeoutMs: Infinity, refreshOnVisible: true });
  }

  private parse(raw: unknown): View | null {
    if (this.config.kind === 'song') return songView(raw, this.root.dataset.login ?? '');
    return queueView(raw, { turn: (wait) => this.turn(wait), playingNow: this.config.texts.playingNow ?? '' });
  }

  private turn(wait?: number): string {
    if (wait === undefined) return '';
    const { playsIn = '', playsNext = '' } = this.config.texts;
    return wait < 60 ? playsNext : fillText(playsIn, { wait: this.wait(wait) });
  }

  private async poll(): Promise<boolean> {
    if (document.hidden) return false;
    try {
      const res = await fetch(this.root.dataset.pollUrl ?? '', { headers: { accept: 'application/json' } });
      this.apply(res.ok ? await res.json() : null);
    } catch {
      this.trouble = true;
      this.render();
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
    return this.view.rows.map((row) => (row.joinedAt ? waitedSeconds(row, this.nowMs) : 0));
  }

  private render(): void {
    const waits = this.waits();
    this.renderSpots(waits);
    this.renderRows(waits);
    this.renderStatus();
  }

  private nextCard(): { name: string; face: string | null } {
    const { texts } = this.config;
    const { current, random } = this.view;
    if (!current) return { name: texts.nobody, face: null };
    return random ? { name: texts.drawNext ?? '', face: null } : { name: current.name, face: current.face };
  }

  private renderSpots(waits: number[]): void {
    const { current } = this.view;
    const { name, face } = this.nextCard();
    setText(this.root, 'next-value', name);
    setLink(slot(this.root, 'next-link'), current?.href ?? '');
    setText(this.root, 'next-meta', current ? this.nextMeta(current, waits) : this.config.texts.emptyTitle);
    const plate = slot<HTMLElement>(this.root, 'next-face');
    if (plate) this.setFace(plate, face);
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
    if (this.config.kind === 'song') return current.detail;
    return this.view.random ? '' : this.wait(waits[this.view.rows.indexOf(current)] ?? 0);
  }

  private setFace(face: HTMLElement, name: string | null): void {
    face.hidden = name === null;
    if (name !== null && face.dataset.bolota !== name) {
      face.dataset.bolota = name;
      fillBolotas(face.parentElement ?? this.root);
    }
  }

  private visible(): Row[] {
    return this.needle ? this.view.rows.filter((row) => row.search.includes(this.needle)) : this.view.rows;
  }

  private renderRows(waits: number[]): void {
    const table = this.root.querySelector<HTMLElement>('[data-board-table]');
    const template = this.root.querySelector<HTMLTemplateElement>('template[data-row-template]');
    if (!table || !template) return;
    const shown = this.visible();
    const longest = Math.max(1, ...waits);
    const keep = new Set(shown.map((row) => row.key));
    for (const [key, el] of this.rows) {
      if (keep.has(key)) continue;
      el.remove();
      this.rows.delete(key);
    }
    shown.forEach((row) => {
      const index = this.view.rows.indexOf(row);
      this.place(table, template, row, { waited: waits[index] ?? 0, longest });
    });
    table.hidden = shown.length === 0;
    this.renderEmpty(shown.length === 0);
    fillBolotas(table);
  }

  private rowElement(template: HTMLTemplateElement, key: string): HTMLElement {
    const known = this.rows.get(key);
    if (known) return known;
    const el = (template.content.firstElementChild as HTMLElement).cloneNode(true) as HTMLElement;
    this.rows.set(key, el);
    return el;
  }

  private place(table: HTMLElement, template: HTMLTemplateElement, row: Row, spot: Spot): void {
    const { waited, longest } = spot;
    const el = this.rowElement(template, row.key);
    el.classList.toggle('qp-row--next', row.next);
    el.classList.toggle('qp-row--playing', !row.joinedAt);
    el.style.setProperty('--share', String(Math.max(MIN_SHARE, waited / longest)));
    setText(el, 'rank', row.rank);
    setText(el, 'name', row.name);
    setLink(slot(el, 'name'), row.href);
    setText(el, 'detail', row.detail);
    setText(el, 'wait', row.joinedAt ? this.wait(waited) : '');
    const face = slot<HTMLElement>(el, 'face');
    if (face) face.dataset.bolota = row.face;
    table.appendChild(el);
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
    const { shown } = this.view;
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
  new Board(root, config).start();
}
