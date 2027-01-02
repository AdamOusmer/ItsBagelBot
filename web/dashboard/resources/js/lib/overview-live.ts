// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type StreamMeta = {
  live: boolean;
  title: string;
  gameName: string;
  startedAt: string | null;
  viewers: number | null;
  ok: boolean;
};

export type StreamRecord = {
  startedAt: string;
  endedAt: string;
  messages: number;
  answered: number;
  redemptions: number;
  points: number;
};

export type StreamHistory = {
  currentStartedAt: string | null;
  recent: StreamRecord[];
  month: { streams: number; minutes: number; messages: number; answered: number; redemptions: number; points: number };
  ok: boolean;
};

export type StreamCounters = {
  messages: string;
  answered: string;
  redemptions: string;
  ok: boolean;
};

export type ChatVolume = {
  buckets: number[];
  commandTicks: number[];
  now: number;
  peak: number;
  ok: boolean;
};

export type ActivityKind =
  | 'command'
  | 'timer'
  | 'reward'
  | 'loyalty'
  | 'event'
  | 'queue';

export type ActivityRow = {
  id: string;
  kind: ActivityKind;
  text: string;
  meta: string;
  at: string;
};

export type ActivityFeed = {
  rows: ActivityRow[];
  medianMs: number | null;
  dropped: number;
  ok: boolean;
};

export type AnsweredCommand = { name: string; count: number };
export type AnsweredTonight = { commands: AnsweredCommand[]; ok: boolean };

export function degradedStreamMeta(): StreamMeta {
  return {
    live: false,
    title: '',
    gameName: '',
    startedAt: null,
    viewers: null,
    ok: false
  };
}

export function degradedStreamHistory(): StreamHistory {
  return { currentStartedAt: null, recent: [], month: { streams: 0, minutes: 0, messages: 0, answered: 0, redemptions: 0, points: 0 }, ok: false };
}

export function degradedStreamCounters(): StreamCounters {
  return { messages: '0', answered: '0', redemptions: '0', ok: false };
}

export function degradedChatVolume(): ChatVolume {
  return { buckets: [], commandTicks: [], now: 0, peak: 0, ok: false };
}

export function degradedActivityFeed(): ActivityFeed {
  return { rows: [], medianMs: null, dropped: 0, ok: false };
}

export function degradedAnsweredTonight(): AnsweredTonight {
  return { commands: [], ok: false };
}

export function allRead<T>(vals: (T | null)[]): vals is T[] {
  return vals.every((v) => v !== null);
}

export function finiteOrNull(raw: unknown): number | null {
  const n = Number(raw);
  return Number.isFinite(n) ? n : null;
}

export function formatDuration(minutes: number): string {
  const m = Math.max(0, Math.floor(minutes));
  const h = Math.floor(m / 60);
  return h > 0 ? `${h}h ${String(m % 60).padStart(2, '0')}m` : `${m}m`;
}

export function minutesSince(iso: string | null, now: number): number {
  if (!iso) return 0;
  const then = Date.parse(iso);
  if (!Number.isFinite(then)) return 0;
  return Math.max(0, Math.floor((now - then) / 60_000));
}

const CLOCK: Intl.DateTimeFormatOptions = { hour: 'numeric', minute: '2-digit' };
const DAY: Intl.DateTimeFormatOptions = { month: 'short', day: 'numeric' };

export function momentFace(iso: string | null, now: number, locale?: string): string {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  const today = d.toDateString() === new Date(now).toDateString();
  return new Intl.DateTimeFormat(locale, today ? CLOCK : { ...DAY, ...CLOCK }).format(d);
}

const streamTime = (locale?: string) => new Intl.DateTimeFormat(locale, { weekday: 'short', ...DAY, ...CLOCK });

export function streamSpan(stream: StreamRecord, locale?: string): string {
  return streamTime(locale).formatRange(new Date(stream.startedAt), new Date(stream.endedAt));
}

export function streamStart(stream: StreamRecord, locale?: string): string {
  return streamTime(locale).format(new Date(stream.startedAt));
}

export function streamLength(stream: StreamRecord): string {
  return formatDuration(minutesSince(stream.startedAt, Date.parse(stream.endedAt)));
}

export type LiveSnapshot = {
  stream: StreamMeta;
  history: StreamHistory;
  counters: StreamCounters;
  volume: ChatVolume;
  feed: ActivityFeed;
  answered: AnsweredTonight;
};

export type LiveLanes = Partial<LiveSnapshot>;

export const LIVE_STALE_MS = 15_000;

export const LIVE_LANES = ['stream', 'history', 'counters', 'volume', 'feed', 'answered'] as const satisfies readonly (keyof LiveSnapshot)[];
export type LiveLane = (typeof LIVE_LANES)[number];

export type LiveState = { live: LiveLanes; healthy: LiveLane[] };

export function applyLiveFrame(previous: LiveState, raw: string): LiveState {
  if (raw === '{}') return previous;
  try {
    const next: LiveSnapshot = JSON.parse(raw);
    const healthy = LIVE_LANES.filter((lane) => next[lane]?.ok === true);
    return { live: mergeLive(previous.live, next, healthy), healthy };
  } catch {
    return { live: previous.live, healthy: [] };
  }
}

function mergeLive(prev: LiveLanes, next: LiveSnapshot, healthy: LiveLane[]): LiveLanes {
  const merged: Record<string, unknown> = { ...prev };
  for (const lane of healthy) {
    const before = prev[lane];
    const value = next[lane];
    if (before === undefined || JSON.stringify(before) !== JSON.stringify(value)) merged[lane] = value;
  }
  return merged as LiveLanes;
}

export function isFreshChannel(meta: StreamMeta, history: StreamHistory, commands: { ok: boolean; top: unknown[] }): boolean {
  const neverStreamed = meta.ok && !meta.live && history.ok && history.recent.length === 0;
  return neverStreamed && commands.ok && commands.top.length === 0;
}
