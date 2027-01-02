// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { ChatFact, ChatMessageFact, FeedEvent, Identity, Part } from './feed';

type EventMillis = number;

export function instant(at: ChatFact['at']): EventMillis {
  return Date.parse(String(at).replace(/(\.\d{3})\d+/, '$1'));
}

export const LATE_WINDOW_MS = 120_000;

export type ChatLine = Readonly<FeedEvent>;
export type ChatChange = { readonly added: readonly ChatLine[]; readonly removed: boolean; readonly reset: boolean };

const frozen = <T>(value: T): T => Object.freeze(value) as T;

export const chatReset: ChatChange = frozen({ added: frozen([]), removed: true, reset: true });

type Entry = { readonly line: ChatLine; readonly ms: EventMillis };
type State = {
  readonly entries: readonly Entry[];
  readonly deleted: ReadonlyMap<string, number>;
  readonly users: ReadonlyMap<string, number>;
  readonly cleared: number;
  readonly floor: number;
  readonly latest: number;
  readonly seq: FeedEvent['seq'];
};
type Markers = Pick<State, 'deleted' | 'users' | 'cleared'>;
type Keyed = { id: string; user?: { id?: string } };
type Fields = Record<string, unknown>;

const isRecord = (value: unknown): value is Fields => typeof value === 'object' && value !== null && !Array.isArray(value);
const isText = (value: unknown): value is string => typeof value === 'string' && value !== '';
const hasUser = (fact: Fields): boolean => isRecord(fact.user) && isText(fact.user.id);

const shapes: Record<ChatFact['kind'], (fact: Fields) => boolean> = {
  chat: (fact) => isText(fact.id) && hasUser(fact),
  message_deleted: (fact) => isText(fact.id),
  user_cleared: hasUser,
  chat_cleared: () => true
};

const stamped = (fact: Fields): boolean => typeof fact.at === 'string' && Number.isFinite(instant(fact.at));
const shaped = (fact: Fields): boolean =>
  typeof fact.kind === 'string' && matchesShape(fact.kind, fact);
const matchesShape = (kind: string, fact: Fields): boolean =>
  Object.hasOwn(shapes, kind) && shapes[kind as ChatFact['kind']](fact);

function isFact(value: unknown): value is ChatFact {
  if (!isRecord(value) || value.v !== 1) return false;
  return stamped(value) && shaped(value);
}

const textOf = (value: unknown): string | undefined => (typeof value === 'string' ? value : undefined);

const partOf = (part: Fields): Part =>
  frozen<Part>({ t: part.t === 'emote' ? 'emote' : 'text', text: textOf(part.text), id: textOf(part.id) });

const identityOf = (user: Fields): Identity =>
  frozen<Identity>({ id: textOf(user.id), login: textOf(user.login), name: textOf(user.name), color: textOf(user.color) });

function messageOf(value: unknown): FeedEvent['message'] {
  if (!isRecord(value)) return undefined;
  const parts = Array.isArray(value.parts) ? frozen(value.parts.filter(isRecord).map(partOf)) : undefined;
  return frozen({ text: textOf(value.text), parts });
}

function lineOf(fact: ChatMessageFact, seq: FeedEvent['seq']): ChatLine {
  const { id, at, user, badges, message } = fact;
  const kept = Array.isArray(badges) ? frozen(badges.filter(isText)) : undefined;
  return frozen<FeedEvent>({ id, kind: 'chat', at, user: identityOf(user), badges: kept, message: messageOf(message), seq });
}

function hiddenBy(markers: Markers, item: Keyed, ms: EventMillis): boolean {
  const user = markers.users.get(item.user?.id ?? '') ?? -Infinity;
  return markers.deleted.has(item.id) || ms <= Math.max(markers.cleared, user);
}

const fresh = (marker: ReadonlyMap<string, number>, horizon: EventMillis): ReadonlyMap<string, number> =>
  new Map([...marker].filter(([, ms]) => ms >= horizon));

const byTime = (a: Entry, b: Entry): number => a.ms - b.ms || a.line.seq - b.line.seq;

type Handler = (draft: Draft, fact: ChatFact, ms: EventMillis) => void;
const handlers: { [K in ChatFact['kind']]: (draft: Draft, fact: Extract<ChatFact, { kind: K }>, ms: EventMillis) => void } = {
  chat: (draft, fact, ms) => draft.add(fact, ms),
  message_deleted: (draft, fact, ms) => draft.mark(draft.deleted, fact.id, ms),
  user_cleared: (draft, fact, ms) => draft.mark(draft.users, fact.user.id, ms),
  chat_cleared: (draft, _fact, ms) => draft.clear(ms)
};

class Draft {
  readonly entries: Entry[];
  readonly ids: Set<string>;
  readonly deleted: Map<string, number>;
  readonly users: Map<string, number>;
  cleared: number;
  floor: number;
  latest: number;
  seq: FeedEvent['seq'];
  removed = false;
  readonly #start: number;
  #ordered = true;

  constructor(state: State) {
    this.entries = [...state.entries];
    this.ids = new Set(state.entries.map(({ line }) => line.id));
    this.deleted = new Map(state.deleted);
    this.users = new Map(state.users);
    this.cleared = state.cleared;
    this.floor = state.floor;
    this.latest = state.latest;
    this.seq = state.seq;
    this.#start = state.seq;
  }

  fact(fact: ChatFact): void {
    const ms = instant(fact.at);
    this.latest = Math.max(this.latest, ms);
    (handlers[fact.kind] as Handler)(this, fact, ms);
  }

  add(fact: ChatMessageFact, ms: EventMillis): void {
    if (this.#rejects(fact, ms)) return;
    this.seq += 1;
    this.ids.add(fact.id);
    if (ms < (this.entries.at(-1)?.ms ?? -Infinity)) this.#ordered = false;
    this.entries.push({ line: lineOf(fact, this.seq), ms });
  }

  mark(marker: Map<string, number>, key: string, ms: EventMillis): void {
    marker.set(key, Math.max(marker.get(key) ?? -Infinity, ms));
    this.#sweep();
  }

  clear(ms: EventMillis): void {
    this.cleared = Math.max(this.cleared, ms);
    this.#sweep();
  }

  finish(limit: number): { state: State; change: ChatChange } {
    if (!this.#ordered) this.entries.sort(byTime);
    const cut = Math.max(0, this.entries.length - limit);
    const evicted = this.entries[cut - 1];
    const entries = frozen(this.entries.slice(cut));
    const horizon = this.latest - LATE_WINDOW_MS;
    const state = frozen<State>({
      entries,
      deleted: fresh(this.deleted, horizon),
      users: fresh(this.users, horizon),
      cleared: this.cleared,
      floor: Math.max(this.floor, evicted?.ms ?? -Infinity),
      latest: this.latest,
      seq: this.seq
    });
    const added = frozen(entries.filter(({ line }) => line.seq > this.#start).map(({ line }) => line));
    return { state, change: frozen({ added, removed: this.removed, reset: false }) };
  }

  #rejects(fact: ChatMessageFact, ms: EventMillis): boolean {
    if (this.ids.has(fact.id)) return true;
    if (ms <= this.floor) return true;
    return ms < this.latest - LATE_WINDOW_MS || hiddenBy(this, fact, ms);
  }

  #sweep(): void {
    this.removed = true;
    const kept = this.entries.filter(({ line, ms }) => !hiddenBy(this, line, ms));
    this.entries.splice(0, this.entries.length, ...kept);
  }
}

export class ChatProjection {
  static readonly empty: ChatProjection = new ChatProjection(
    frozen<State>({
      entries: frozen([]),
      deleted: new Map(),
      users: new Map(),
      cleared: -Infinity,
      floor: -Infinity,
      latest: -Infinity,
      seq: 0
    })
  );

  private constructor(private readonly state: State) {
    Object.freeze(this);
  }

  get lines(): readonly ChatLine[] {
    return this.state.entries.map(({ line }) => line);
  }

  apply(items: readonly unknown[], limit: number): { projection: ChatProjection; change: ChatChange } {
    const draft = new Draft(this.state);
    items.filter(isFact).forEach((fact) => draft.fact(fact));
    const { state, change } = draft.finish(limit);
    return { projection: new ChatProjection(state), change };
  }

  hidden(item: FeedEvent): boolean {
    return hiddenBy(this.state, item, instant(item.at));
  }
}

export class ChatFeed {
  live = ChatProjection.empty;

  constructor(private readonly count: number) {}

  batch(payload: { items: unknown[] }): ChatChange {
    const items = Array.isArray(payload?.items) ? payload.items : [];
    const { projection, change } = this.live.apply(items, this.count);
    this.live = projection;
    return change;
  }

  resetChat(): ChatChange {
    this.live = ChatProjection.empty;
    return chatReset;
  }
}
