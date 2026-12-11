// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { fillBolotas } from '@bagel/ui/lib/enhance/bolota';
import { enhanceSegmentedControl } from '@bagel/ui/lib/enhance/segmented-control';
import { livePoll } from '@bagel/ui/lib/live-poll';
import { reduceMotion } from '@bagel/ui/lib/motion-query';
import { subscribe } from '@bagel/ui/lib/raf-loop';
import { commandsHref } from '@bagel/kit/site-links';
import { formatCounterValue } from '@bagel/kit/validation';
import { isLoginShape } from '#lib/public-login';
import { StatsCounter } from '#lib/stats-odometer';
import { exactDisplay, formatStatTotal, validBoards, validStats } from '#lib/stats-values';
import type { PublicBoards, PublicStats } from '#lib/wire/public';
import { fetchJson, fillText, pageConfig, setText, slot } from './config';

const STATS_POLL_MS = 1000;
const BOARDS_POLL_MS = 10000;
const MIN_SHARE = 0.04;

interface Texts {
  rateNa: string;
  processedTotal: string;
  rightNow: string;
  minuteAverage: string;
  unknownChannel: string;
  feedRankedNote: string;
  degraded: string;
  boardsUnavailable: string;
}

interface Config {
  locale: string;
  stats: unknown;
  boards: unknown;
  texts: Texts;
}

type Tile = 'messages' | 'events';
interface TileReading {
  raw: string;
  animated: number;
  rate: number | null;
  average: number | null;
}
type Row = { id: string; name: string; value: string; share: number };

const EMPTY_STATS: PublicStats = {
  messages_total: '0',
  events_total: '0',
  msg_rate: null,
  event_rate: null,
  msg_rate_now: null,
  event_rate_now: null,
  degraded: true
};

const EMPTY_BOARDS: PublicBoards = { channels: [], feed: { total: '0', ranked: '0', entries: [] }, degraded: true };

function share(value: number, top: number): number {
  return top > 0 ? Math.max(MIN_SHARE, value / top) : 0;
}

function compactParts(fmt: Intl.NumberFormat, reading: Pick<TileReading, 'raw' | 'animated'>): { value: string; unit: string } {
  const { raw, animated } = reading;
  const exact = BigInt(raw);
  const parts = fmt.formatToParts(exact > BigInt(Number.MAX_SAFE_INTEGER) ? exact : Math.round(animated));
  return {
    value: parts.filter((part) => part.type !== 'compact').map((part) => part.value).join('').trim(),
    unit: parts.find((part) => part.type === 'compact')?.value ?? ''
  };
}

class Stats {
  private live: PublicStats;
  private boards: PublicBoards;
  private degraded: boolean;
  private reduced = false;
  private mountedAt = 0;
  private messages: StatsCounter;
  private events: StatsCounter;
  private display = { messages: 0, events: 0, msgRate: null as number | null, eventRate: null as number | null };
  private rankKey: Tile = 'messages';
  private readonly rateFmt: Intl.NumberFormat;
  private readonly compactFmt: Intl.NumberFormat;

  constructor(
    private readonly config: Config
  ) {
    this.live = validStats(config.stats) ?? EMPTY_STATS;
    this.boards = validBoards(config.boards) ?? EMPTY_BOARDS;
    this.degraded = this.live.degraded;
    this.messages = this.counter({ total: this.live.messages_total, rate: this.live.msg_rate_now ?? this.live.msg_rate }, 0);
    this.events = this.counter({ total: this.live.events_total, rate: this.live.event_rate_now ?? this.live.event_rate }, 0);
    this.rateFmt = new Intl.NumberFormat(config.locale, { minimumFractionDigits: 1, maximumFractionDigits: 1 });
    this.compactFmt = new Intl.NumberFormat(config.locale, { notation: 'compact', maximumFractionDigits: 2 });
    this.display = this.frame(0);
  }

  private counter(seed: { total: string; rate: number | null }, now: number): StatsCounter {
    return new StatsCounter(exactDisplay(Number(seed.total)), seed.rate, now);
  }

  private frame(now: number) {
    const msg = this.messages.read(now, { animateRate: !this.reduced });
    const event = this.events.read(now, { animateRate: !this.reduced });
    return { messages: exactDisplay(msg.total), events: exactDisplay(event.total), msgRate: msg.rate, eventRate: event.rate };
  }

  start(): void {
    this.reduced = reduceMotion.matches;
    this.mountedAt = performance.now();
    this.bindRank();
    this.renderBoards();
    this.renderTiles();
    this.renderBanner();
    let stopOdometer = this.reduced ? () => {} : subscribe((now) => this.tick(now));
    reduceMotion.addEventListener('change', () => {
      this.reduced = reduceMotion.matches;
      stopOdometer();
      this.display = this.frame(performance.now() - this.mountedAt);
      this.renderTiles();
      if (!this.reduced) stopOdometer = subscribe((now) => this.tick(now));
    });
    setInterval(() => {
      if (!this.reduced) return;
      this.display = this.frame(performance.now() - this.mountedAt);
      this.renderTiles();
    }, 1000);
    livePoll(() => this.pollStats(), { firstDelayMs: 0, delayMs: () => STATS_POLL_MS, timeoutMs: Infinity, refreshOnVisible: true });
    livePoll(() => this.pollBoards(), { firstDelayMs: 0, delayMs: () => BOARDS_POLL_MS, timeoutMs: Infinity, refreshOnVisible: true });
  }

  private tick(now: number): boolean {
    this.display = this.frame(now - this.mountedAt);
    this.renderTiles();
    return true;
  }

  private async pollStats(): Promise<boolean> {
    if (document.hidden) return false;
    try {
      this.applySnapshot(await fetchJson('/stats/data'));
    } catch {
      this.degraded = true;
      this.renderBanner();
    }
    return false;
  }

  private async pollBoards(): Promise<boolean> {
    if (document.hidden) return false;
    try {
      this.boards = validBoards(await fetchJson('/stats/boards')) ?? EMPTY_BOARDS;
      this.renderBoards();
      this.renderBanner();
    } catch {
      return false;
    }
    return false;
  }

  private applySnapshot(raw: unknown): void {
    const next = validStats(raw);
    this.degraded = !next || next.degraded;
    this.renderBanner();
    if (!next || next.degraded) return;
    if (next.sampled_at != null && next.sampled_at <= (this.live.sampled_at ?? -1)) return;
    const now = performance.now() - this.mountedAt;
    if (this.live.degraded) {
      this.messages = this.counter({ total: next.messages_total, rate: next.msg_rate_now ?? next.msg_rate }, now);
      this.events = this.counter({ total: next.events_total, rate: next.event_rate_now ?? next.event_rate }, now);
    } else {
      this.messages.update(next.msg_rate_now, now, next.msg_rate);
      this.events.update(next.event_rate_now, now, next.event_rate);
    }
    this.live = next;
    const reading = this.frame(now);
    this.display = this.reduced ? { ...this.display, msgRate: reading.msgRate, eventRate: reading.eventRate } : reading;
    this.renderTiles();
  }

  private renderBanner(): void {
    const { texts } = this.config;
    const banner = document.querySelector<HTMLElement>('[data-stats-banner]');
    if (!banner) return;
    const text = this.degraded ? texts.degraded : this.boards.degraded ? texts.boardsUnavailable : '';
    banner.hidden = text === '';
    const inner = banner.querySelector('[data-banner-text]');
    if (inner && inner.textContent !== text) inner.textContent = text;
  }

  private renderTiles(): void {
    this.renderTile('messages', { raw: this.live.messages_total, animated: this.display.messages, rate: this.display.msgRate, average: this.live.msg_rate });
    this.renderTile('events', { raw: this.live.events_total, animated: this.display.events, rate: this.display.eventRate, average: this.live.event_rate });
  }

  private renderTile(id: Tile, reading: TileReading): void {
    const { raw, animated, rate, average } = reading;
    const tile = document.querySelector<HTMLElement>(`[data-stat="${id}"]`);
    if (!tile) return;
    const { texts, locale } = this.config;
    const compact = compactParts(this.compactFmt, reading);
    const value = slot(tile, 'value');
    if (value?.firstChild && value.firstChild.nodeValue !== compact.value) value.firstChild.nodeValue = compact.value;
    setText(tile, 'unit', compact.unit);
    setText(tile, 'detail', fillText(texts.processedTotal, { count: formatStatTotal(raw, animated, locale) }));
    setText(tile, 'rate', rate === null ? texts.rateNa : this.rateFmt.format(rate));
    const per = slot(tile, 'per');
    if (per) per.hidden = rate === null;
    const minute = average === null ? '' : ` · ${fillText(texts.minuteAverage, { rate: this.rateFmt.format(average) })}`;
    setText(tile, 'avg', `${texts.rightNow}${minute}`);
  }

  private bindRank(): void {
    const group = document.querySelector('[data-rank-by]');
    group?.addEventListener('click', (event) => {
      const buttons = Array.from(group.querySelectorAll<HTMLButtonElement>('button[role="radio"]'));
      const index = buttons.indexOf((event.target as Element).closest<HTMLButtonElement>('button[role="radio"]') as HTMLButtonElement);
      if (index < 0) return;
      this.rankKey = index === 1 ? 'events' : 'messages';
      setText(document, 'rank-label', buttons[index].textContent?.trim() ?? '');
      this.renderBoards();
    });
  }

  private ranked(): Row[] {
    const key = this.rankKey;
    const sorted = [...this.boards.channels].sort((a, b) => {
      const difference = BigInt(b[key]) - BigInt(a[key]) || BigInt(b.messages) - BigInt(a.messages);
      return difference > 0n ? 1 : difference < 0n ? -1 : 0;
    });
    const top = Number(sorted[0]?.[key] ?? 0);
    return sorted.map((row) => ({
      id: row.id,
      name: row.name,
      value: row[key],
      share: share(Number(row[key]), top)
    }));
  }

  private renderBoards(): void {
    const traffic = this.ranked();
    const feed = this.boards.feed;
    const feedTop = Number(feed.entries[0]?.count ?? 0);
    const feedRows = feed.entries.map((row) => ({ id: row.id, name: row.name, value: row.count, share: share(Number(row.count), feedTop) }));
    this.renderBoard('traffic', traffic);
    this.renderBoard('feed', feedRows);
    this.renderFeedMeta(feedRows.length);
    this.renderFaces(traffic);
  }

  private renderBoard(kind: 'traffic' | 'feed', rows: Row[]): void {
    const board = document.querySelector<HTMLElement>(`[data-board="${kind}"]`);
    const table = board?.querySelector<HTMLElement>('[data-board-table]');
    const template = board?.querySelector<HTMLTemplateElement>('template[data-row-template]');
    if (!board || !table || !template) return;
    table.querySelectorAll('[data-board-row]').forEach((row) => row.remove());
    rows.forEach((row, i) => table.appendChild(this.rowOf(template, row, i)));
    table.hidden = rows.length === 0;
    const empty = board.querySelector<HTMLElement>('[data-board-empty]');
    if (empty) empty.hidden = rows.length > 0;
    fillBolotas(table);
  }

  private rowOf(template: HTMLTemplateElement, row: Row, index: number): HTMLElement {
    const el = (template.content.firstElementChild as HTMLElement).cloneNode(true) as HTMLElement;
    el.style.setProperty('--share', String(row.share));
    setText(el, 'rank', String(index + 1));
    setText(el, 'value', formatCounterValue(row.value, this.config.locale));
    const name = slot<HTMLAnchorElement>(el, 'name');
    if (name) this.nameLink(name, row);
    const face = slot(el, 'face');
    if (face) face.dataset.bolota = row.name || row.id;
    return el;
  }

  private nameLink(name: HTMLAnchorElement, row: Row): void {
    name.textContent = row.name || this.config.texts.unknownChannel;
    if (!row.name) {
      name.removeAttribute('href');
      name.classList.add('st-name--muted');
      return;
    }
    name.href = commandsHref(isLoginShape(row.name) ? row.name : row.id);
  }

  private renderFeedMeta(count: number): void {
    const { locale, texts } = this.config;
    const feed = this.boards.feed;
    setText(document, 'feed-total', formatCounterValue(feed.total, locale));
    setText(document, 'feed-note', fillText(texts.feedRankedNote, { count: formatCounterValue(feed.ranked, locale) }));
    const note = document.querySelector<HTMLElement>('[data-feed-note]');
    if (note) note.hidden = count === 0;
  }

  private renderFaces(traffic: Row[]): void {
    const names = (rows: { name: string; id: string }[], seed: string, count: number) =>
      Array.from({ length: count }, (_, i) => rows[i]?.name || rows[i]?.id || `ItsBagelBot-${seed}-${i}`);
    this.nameFaces('[data-crew] svg[data-bolota]', names(this.boards.channels, 'crew', 5));
    this.nameFaces('[data-board="traffic"] [data-board-faces] svg[data-bolota]', names(traffic, 'traffic', 3));
    this.nameFaces('[data-board="feed"] [data-board-faces] svg[data-bolota]', names(this.boards.feed.entries, 'feed', 3));
  }

  private nameFaces(selector: string, names: string[]): void {
    document.querySelectorAll<SVGSVGElement>(selector).forEach((svg, i) => {
      if (names[i]) svg.dataset.bolota = names[i];
    });
    fillBolotas(document);
  }
}

export function mount(): void {
  const config = pageConfig<Config>();
  enhanceSegmentedControl();
  if (config) new Stats(config).start();
}
