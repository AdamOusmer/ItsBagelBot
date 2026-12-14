// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { completeSettings, type ChatSettings, type Settings } from '../lib/chatbox';
import { gradientPaint } from './paint';
import { ChatFeed, instant } from './chat-projection';
import { ModerationDelay } from './moderation-delay';
import type { FeedEvent } from './feed';

const stacks: Record<string, string> = {
  'System sans': 'system-ui, sans-serif',
  'System serif': 'Georgia, serif',
  'System mono': 'ui-monospace, monospace'
};

function node<K extends keyof HTMLElementTagNameMap>(type: K, className = '', text = ''): HTMLElementTagNameMap[K] {
  const element = document.createElement(type);
  element.className = className;
  element.textContent = text;
  return element;
}

function applyFont(host: HTMLElement, style: ChatSettings['style']): void {
  host.style.fontFamily = stacks[style.family] ?? JSON.stringify(style.family) + ', system-ui, sans-serif';
  host.style.fontSize = `${style.size}px`;
  host.style.fontWeight = String(style.weight);
  host.style.color = style.color;
  host.style.setProperty('-webkit-text-stroke', `${style.stroke}px ${style.strokeColor}`);
  host.style.textShadow = style.shadow ? `0 1px ${style.shadow}px ${style.shadowColor}` : 'none';
}

function emoteURL(id?: string): string | undefined {
  if (!id || !/^[a-zA-Z0-9_-]+$/.test(id)) return;
  return `https://static-cdn.jtvnw.net/emoticons/v2/${id}/default/dark/2.0`;
}

function badgeURL(id: string): string | undefined {
  if (!/^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(id)) return;
  return `https://static-cdn.jtvnw.net/badges/v1/${id}/2`;
}

type Run = { text: string; url?: string };

function messageRuns(message: FeedEvent['message']): Run[] {
  const { parts, text } = message ?? {};
  if (!parts?.length) return [{ text: text ?? '' }];
  return parts.map((part) =>
    part.t === 'emote' ? { text: part.text ?? '', url: emoteURL(part.id) } : { text: part.text ?? '' }
  );
}

function messageNodes(message: FeedEvent['message']): Node[] {
  return messageRuns(message).map((run) => {
    if (!run.url) return document.createTextNode(run.text);
    const img = node('img', 'obs-chat-emote');
    img.src = run.url;
    img.alt = run.text;
    return img;
  });
}

const roles: Record<string, { path: string; label: string }> = {
  broadcaster: { label: 'Broadcaster', path: 'M2 6l6 5 4-8 4 8 6-5-3 13H5z' },
  moderator: {
    label: 'Moderator',
    path: 'M12 2l9 4v6c0 4-4 8-9 10-5-2-9-6-9-10V6z M10.5 16l7-7L16 7.5 10.5 13 8 10.5 6.5 12z'
  },
  vip: { label: 'VIP', path: 'M6 4h12l5 6-11 11L1 10z M6 9h12l-2-2H8z' },
  subscriber: { label: 'Subscriber', path: 'M12 1l3.3 7 7.7 1-5.6 5.5 1.4 7.5-6.8-3.7L5.2 22l1.4-7.5L1 9l7.7-1z' },
  founder: { label: 'Founder', path: 'M12 1Q13 11 23 12Q13 13 12 23Q11 13 1 12Q11 11 12 1' }
};

function badge(role: string): HTMLElement[] {
  const url = badgeURL(role);
  if (url) {
    const image = node('img', 'obs-chat-badge-image');
    image.src = url;
    image.alt = '';
    return [image];
  }
  const entry = Object.hasOwn(roles, role) ? roles[role] : undefined;
  if (!entry) return [];
  const glyph = node('span', `obs-chat-badge obs-chat-role-${role}`);
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  const path = document.createElementNS(svg.namespaceURI, 'path');
  path.setAttribute('d', entry.path);
  path.setAttribute('fill-rule', 'evenodd');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.append(path);
  glyph.append(svg);
  glyph.setAttribute('role', 'img');
  glyph.title = entry.label;
  glyph.setAttribute('aria-label', entry.label);
  return [glyph];
}

function authorName({ user = {} }: FeedEvent, settings: ChatSettings): HTMLElement {
  const label = user.name || user.login || '';
  const name = node('strong', 'obs-chat-name', settings.theme === 'studio' ? label : label + ': ');
  const color = user.color ?? '';
  name.style.color = settings.nativeColors && /^#[0-9a-f]{6}$/i.test(color) ? color : settings.nameColor;
  return name;
}

function chatLine(event: FeedEvent, settings: ChatSettings): HTMLElement {
  const line = node('div', `obs-chat-line obs-chat-${settings.theme}`);
  const name = authorName(event, settings);
  const message = settings.emotes ? messageNodes(event.message) : [document.createTextNode(event.message?.text ?? '')];
  const badges = settings.badges ? (event.badges ?? []).flatMap(badge) : [];
  if (settings.theme === 'studio') {
    const author = node('div', 'obs-chat-author');
    author.append(...badges, name);
    line.append(author, ...message);
  } else {
    line.append(...badges, name, ...message);
  }
  return line;
}

function chatAllowed(event: FeedEvent, settings: ChatSettings): boolean {
  if (settings.hideCommands && event.message?.text?.trimStart().startsWith('!')) return false;
  const id = event.user?.id;
  return !id || !settings.hideUsers.some((user) => user.trim() === id);
}

type Row = { key: string; ms: number; line: FeedEvent };
export class Chatbox {
  #feed: ChatFeed;
  #delay: ModerationDelay;
  #pending?: ReturnType<typeof setTimeout>;
  #rows: Row[] = [];
  #nodes = new Map<string, HTMLElement>();
  #expires?: ReturnType<typeof setTimeout>;
  #paint?: number;
  readonly settings: ChatSettings;
  readonly host = node('div', 'obs-chatbox');

  constructor(root: HTMLElement, config: Settings) {
    const settings = (this.settings = completeSettings(config));
    this.#feed = new ChatFeed(settings.count);
    this.#delay = new ModerationDelay(settings.moderationDelay);
    const host = this.host;
    applyFont(host, settings.style);
    const bg = settings.background;
    host.style.setProperty('--chat-fill', bg ? gradientPaint(bg) : null);
    host.style.setProperty('--chat-alpha', bg ? String(bg.opacity / 100) : null);
    host.style.setProperty('--chat-spacing', settings.spacing + 'px');
    host.classList.toggle('obs-chat-right', settings.align === 'right');
    host.classList.toggle('obs-chat-custom', !!bg);
    host.classList.toggle('obs-chat-bottom', settings.direction === 'newest_last');
    root.replaceChildren(host);
  }

  receive(batch: { items: unknown[] } | null): void {
    const change = batch ? this.#feed.batch(batch) : this.#feed.resetChat();
    if (change.removed) {
      this.#rows = this.#rows.filter((row) => !change.reset && !this.#feed.live.hidden(row.line));
      this.#schedule();
    }
    this.#delay.receive(change, this.#feed.live, performance.now());
    this.#flush();
  }

  #flush(): void {
    const now = performance.now();
    const ready = this.#delay.release(now);
    if (ready) this.append(ready);
    const due = this.#delay.nextDue;
    if (due === undefined || this.#pending !== undefined) return;
    this.#pending = setTimeout(
      () => {
        this.#pending = undefined;
        this.#flush();
      },
      Math.max(0, due - now)
    );
  }

  append(lines: readonly FeedEvent[]): void {
    const now = Date.now();
    for (const line of lines) {
      if (!chatAllowed(line, this.settings)) continue;
      const ms = this.settings.moderationDelay ? now : instant(line.at);
      this.#rows.push({ key: line.id, line, ms });
    }
    this.#rows = this.#rows.sort((a, b) => a.ms - b.ms).slice(-this.settings.count);
    this.#schedule();
  }

  dispose(): void {
    if (this.#paint !== undefined) cancelAnimationFrame(this.#paint);
    clearTimeout(this.#expires);
    clearTimeout(this.#pending);
    this.host.remove();
  }

  #schedule(): void {
    if (this.#paint !== undefined) return;
    this.#paint = requestAnimationFrame(() => {
      this.#paint = undefined;
      this.#render(Date.now());
    });
  }

  #render(now: number): void {
    clearTimeout(this.#expires);
    const rows = this.#window(now);
    this.#reconcile(rows);
    if (!this.settings.fade || !rows.length) return;
    const oldest = this.settings.direction === 'newest_first' ? rows[rows.length - 1] : rows[0];
    const delay = oldest.ms + this.settings.fade * 1000 - now;
    this.#expires = setTimeout(() => this.#schedule(), Math.max(1, delay));
  }

  #window(now: number): Row[] {
    const { fade, count, direction } = this.settings;
    const start = fade === 0 ? -Infinity : now - fade * 1000;
    const rows = this.#rows.filter((row) => row.ms > start).slice(-count);
    return direction === 'newest_first' ? rows.reverse() : rows;
  }

  #prune(rows: Row[]): void {
    const keys = new Set(rows.map((row) => row.key));
    for (const [key, element] of this.#nodes) {
      if (!keys.has(key)) this.#drop(key, element);
    }
  }

  #reconcile(rows: Row[]): void {
    this.#prune(rows);
    let cursor = this.host.firstElementChild;
    for (const row of rows) {
      const element = this.#nodes.get(row.key) ?? this.#create(row);
      if (element === cursor) cursor = element.nextElementSibling;
      else this.host.insertBefore(element, cursor);
    }
  }

  #create(row: Row): HTMLElement {
    const element = chatLine(row.line, this.settings);
    this.#nodes.set(row.key, element);
    return element;
  }

  #drop(key: string, element: HTMLElement): void {
    element.remove();
    this.#nodes.delete(key);
  }
}
