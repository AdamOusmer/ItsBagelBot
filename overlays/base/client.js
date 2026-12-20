// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
/** @typedef {'played'|'duplicate'|'dropped'|'expired'} AckReason */
/** @typedef {{alert: OverlayAlert, expiresMs: number, started: boolean, finished: boolean}} QueuedAlert */
/** @typedef {{started: (reason?: AckReason) => void, done: () => void, expired: () => boolean}} Playback */
/** @typedef {(message: {data: string}) => void} StreamListener */
/** @typedef {{close: () => void, addEventListener: (name: string, fn: StreamListener) => void, onerror: (() => void) | null}} StreamSource */
/** @typedef {{
 * EventSource: new (url: string, headers?: Record<string,string>) => StreamSource,
 * basePath: string, headers?: Record<string,string>, token: string, storage: Storage,
 * now: () => number, random: () => number, fetch: typeof fetch,
 * setTimeout: (fn: () => void, ms: number) => number, clearTimeout: (id: number|null) => void,
 * pageVersion?: string, onTest?: () => void, reload?: (bypass?: boolean) => void, onStop: (reason: string) => void,
 * onFeed: (event: FeedEvent) => void, onRevision: (revision: number) => void,
 * onAlert: (event: OverlayAlert, controls: Playback) => void
 * }} OverlayEnv */
var createOverlayClient = (function () {
  const ACK_ATTEMPTS = 3;
  const ACK_GAP_MS = 1000;
  const ACK_SETTLED = [200, 204, 401, 404];
  const PROGRESS_MS = 15000;
  const RELOAD_DELAY_MS = 60000;
  const RELOAD_SPREAD_MS = 15000;
  const PROGRESS_BATCH = 32;
  const MIN_RETRY_MS = 500;
  const FIRST_RETRY_MS = 1000;
  const MAX_RETRY_MS = 15000;
  const JSON_HEADERS = { 'Content-Type': 'application/json' };
  const HANDSHAKE_MS = 30000;
  const REQUEST_MS = 10000;

  /** @param {number} status */
  function isOk(status) {
    return status >= 200 && status < 300;
  }

  /** @param {Response|null} response @param {number} now */
  function retryAfterMs(response, now) {
    const raw = response && response.headers.get('retry-after');
    if (!raw) return 0;
    const seconds = Number(raw);
    const delay = Number.isFinite(seconds) ? seconds * 1000 : Date.parse(raw) - now;
    return Math.max(0, delay || 0);
  }

  class SeenStore {
    /** @param {Storage} storage @param {string} key @param {() => number} now @param {Record<string,number>} carried */
    constructor(storage, key, now, carried) {
      this.storage = storage;
      this.key = key;
      this.now = now;
      /** @type {Record<string, number>} */
      this.entries = Object.assign(Object.create(null), carried);
      this.merge();
    }

    merge() {
      Object.assign(this.entries, this.load());
      this.prune();
    }

    load() {
      try {
        const parsed = JSON.parse(this.storage.getItem(this.key) || '{}');
        return parsed !== null && typeof parsed === 'object' ? parsed : {};
      } catch (_) {
        return {};
      }
    }

    /** @param {string} id */
    has(id) {
      this.merge();
      return Object.prototype.hasOwnProperty.call(this.entries, id);
    }

    /** @param {string} id @param {number} expiresMs */
    add(id, expiresMs) {
      this.merge();
      this.entries[id] = expiresMs;
      this.prune();
      this.save();
    }

    prune() {
      const now = this.now();
      const stale = Object.keys(this.entries).filter((id) => !(this.entries[id] > now));
      stale.forEach((id) => delete this.entries[id]);
      if (stale.length > 0) this.save();
    }

    save() {
      try {
        this.storage.setItem(this.key, JSON.stringify(this.entries));
      } catch (_) {}
    }
  }

  class Backoff {
    /** @param {() => number} random */
    constructor(random) {
      this.random = random;
      this.step = 0;
    }

    /** @param {number} floorMs */
    next(floorMs) {
      const cap = Math.min(MAX_RETRY_MS, FIRST_RETRY_MS * Math.pow(2, this.step));
      this.step += 1;
      const lower = Math.max(floorMs, MIN_RETRY_MS);
      return Math.min(2147483647, lower + this.random() * (cap - MIN_RETRY_MS));
    }

    reset() {
      this.step = 0;
    }
  }

  class Http {
    /** @param {OverlayEnv} env */
    constructor(env) {
      this.env = env;
    }

    /** @param {string} path @param {RequestInit} init */
    send(path, init) {
      /** @type {RequestInit} */
      const options = Object.assign({ credentials: 'same-origin', redirect: 'error', cache: 'no-store' }, init);
      options.headers = Object.assign({}, options.headers, this.env.headers);
      if (typeof AbortSignal !== 'undefined' && AbortSignal.timeout) options.signal = AbortSignal.timeout(REQUEST_MS);
      return this.env.fetch(this.env.basePath + path, options).catch(() => null);
    }

    /** @param {string} path @param {object} body */
    post(path, body) {
      return this.send(path, { method: 'POST', headers: JSON_HEADERS, body: JSON.stringify(body) });
    }

    /** @param {string} handle @param {AckReason} reason */
    async ack(handle, reason) {
      for (let attempt = 0; attempt < ACK_ATTEMPTS; attempt++) {
        const response = await this.post('/ack', { handle: handle, reason: reason });
        if (response && ACK_SETTLED.includes(response.status)) return;
        await new Promise((resolve) => this.env.setTimeout(() => resolve(undefined), ACK_GAP_MS));
      }
    }

    shown() {
      this.post('/shown', {});
    }

    /** @param {string[]} handles */
    progress(handles) {
      for (let start = 0; start < handles.length; start += PROGRESS_BATCH) {
        this.post('/progress', { handles: handles.slice(start, start + PROGRESS_BATCH) });
      }
    }
  }

  class OverlayClient {
    /** @param {OverlayEnv} env */
    constructor(env) {
      this.env = env;
      this.http = new Http(env);
      this.skewMs = 0;
      this.seen = this.seenFor(env.basePath, {});
      this.backoff = new Backoff(env.random);
      /** @type {QueuedAlert[]} */
      this.queue = [];
      /** @type {Set<string>} */
      this.queued = new Set();
      this.busy = false;
      this.running = false;
      this.generation = 0;
      this.source = null;
      this.pending = null;
      this.reconnectTimer = null;
      this.handoffTimer = null;
      this.progressTimer = null;
      this.reloadTimer = null;
      this.exchanged = false;
      /** @type {WeakMap<StreamSource, {last:number, limit:number}>} */
      this.activity = new WeakMap();
    }

    /** @param {string} key @param {Record<string,number>} carried */
    seenFor(key, carried) {
      return new SeenStore(this.env.storage, 'bb_seen:' + key, () => this.serverNow(), carried);
    }

    serverNow() {
      return this.env.now() + this.skewMs;
    }

    shown() {
      this.http.shown();
    }

    start() {
      if (this.running) return;
      this.running = true;
      this.scheduleProgress();
      this.reconnect();
    }

    stop() {
      this.running = false;
      this.generation += 1;
      this.dropStreams();
      [this.reconnectTimer, this.progressTimer].forEach((timer) => this.env.clearTimeout(timer));
      this.reconnectTimer = null;
      this.progressTimer = null;
      this.queue = [];
      this.queued.clear();
      this.busy = false;
    }

    /** @param {string} reason */
    finish(reason) {
      this.stop();
      this.env.onStop(reason);
    }

    dropStreams() {
      this.generation += 1;
      [this.source, this.pending].forEach((source) => source && source.close());
      this.source = null;
      this.pending = null;
      this.env.clearTimeout(this.reloadTimer);
      this.reloadTimer = null;
      this.env.clearTimeout(this.handoffTimer);
      this.handoffTimer = null;
    }

    /** @param {boolean} [handoff] */
    async exchangeThenOpen(handoff) {
      const generation = this.generation;
      const response = await this.http.post('/session', { token: this.env.token });
      if (generation !== this.generation) return;
      const status = response ? response.status : 0;
      if (status === 404) return this.finish('gone');
      if (!isOk(status)) return this.retryLater(handoff, response);
      this.exchanged = true;
      this.attach(handoff);
    }

    /** @param {boolean} [handoff] */
    attach(handoff) {
      if (!handoff) {
        this.source = this.open();
        return;
      }
      this.handoffTimer = null;
      this.pending = this.open();
    }

    /** @param {boolean} [handoff] */
    async reconnect(handoff) {
      const generation = this.generation;
      const response = await this.http.send('/events', { method: 'HEAD' });
      if (generation !== this.generation) return;
      const status = response ? response.status : 0;
      if (status === 204) return this.staleSession(handoff);
      if (isOk(status)) return this.attach(handoff);
      if (status === 401 && this.env.token) return this.exchangeThenOpen(handoff);
      this.retryLater(handoff, response);
    }

    /** @param {boolean} [handoff] */
    staleSession(handoff) {
      if (!this.env.token || this.exchanged) return this.finish('gone');
      return this.exchangeThenOpen(handoff);
    }

    /** @param {boolean} [handoff] @param {Response|null} [response] */
    retryLater(handoff, response = null) {
      const delay = this.backoff.next(retryAfterMs(response, this.env.now()));
      const timer = this.env.setTimeout(() => this.reconnect(handoff), delay);
      if (handoff) this.handoffTimer = timer;
      else this.reconnectTimer = timer;
    }

    open() {
      const source = new this.env.EventSource(this.env.basePath + '/events', this.env.headers);
      this.activity.set(source, { last: this.env.now(), limit: HANDSHAKE_MS });
      OverlayProtocol.names.forEach((name) => {
        source.addEventListener(name, (message) => this.dispatch(source, name, message.data));
      });
      source.onerror = () => this.failed(source);
      return source;
    }

    /** @param {StreamSource} source @param {string} name @param {string} raw */
    dispatch(source, name, raw) {
      if (!this.accepts(source, name)) return;
      const event = this.decode(source, name, raw);
      if (!event) return;
      const activity = this.activity.get(source);
      if (!activity) return;
      activity.last = this.env.now();
      if (source === this.pending || !this.handoffActive()) this.backoff.reset();
      if (event.type === 'ready') return this.ready(source, event.data, activity);
      if (event.type !== 'heartbeat') this.route(source, event);
    }

    /** @param {StreamSource} source @param {string} name */
    accepts(source, name) {
      return source === this.source || (source === this.pending && name === 'ready');
    }

    /** @param {StreamSource} source @param {string} name @param {string} raw */
    decode(source, name, raw) {
      const event = OverlayProtocol.decode(name, raw);
      if (!event && name === 'ready') this.failed(source);
      return event;
    }

    /** @param {StreamSource} source @param {Extract<OverlayEvent, {type: 'support'}>['data']} data */
    support(source, data) {
      if (source !== this.source) return;
      if (data.command === 'test') return this.env.onTest?.();
      return this.env.reload?.(data.command === 'bypass');
    }

    /** @param {StreamSource} source @param {Exclude<OverlayEvent, {type: 'ready'|'heartbeat'}>} event */
    route(source, event) {
      switch (event.type) {
        case 'support': return this.support(source, event.data);
        case 'alert': return this.receive(event.data);
        case 'revision': return this.env.onRevision(event.data);
        case 'reconnect': return this.beginHandoff(event.data.after_ms);
        case 'chat':
          if (source === this.source) this.env.onFeed(event);
          return;
        case 'mcsr':
        case 'songs': return this.env.onFeed(event);
      }
    }

    /** @param {StreamSource|null} source */
    checkStream(source) {
      if (!source) return;
      const activity = this.activity.get(source);
      if (activity && this.env.now() - activity.last >= activity.limit) this.failed(source);
    }

    /** @param {StreamSource} source */
    failed(source) {
      if (source === this.pending) {
        source.close();
        this.pending = null;
        this.retryLater(this.source !== null);
        return;
      }
      if (source !== this.source) return;
      this.env.onFeed({ type: 'chat_reset', data: {} });
      if (this.pending) return this.adoptPending();
      this.dropStreams();
      this.retryLater();
    }

    adoptPending() {
      this.source?.close();
      this.source = null;
    }

    handoffActive() {
      return this.pending !== null || this.handoffTimer !== null;
    }

    /** @param {number} delayMs */
    beginHandoff(delayMs) {
      if (this.handoffActive()) return;
      this.scheduleHandoff(delayMs);
    }

    /** @param {number} delayMs */
    scheduleHandoff(delayMs) {
      this.handoffTimer = this.env.setTimeout(() => {
        this.handoffTimer = null;
        this.pending = this.open();
      }, delayMs);
    }

    /** @param {StreamSource} source @param {OverlayReady} info @param {{limit: number}} activity */
    ready(source, info, activity) {
      activity.limit = info.heartbeat_ms ? info.heartbeat_ms * 3 : Infinity;
      this.promote(source);
      if (typeof info.now === 'number') this.skewMs = info.now - this.env.now();
      if (typeof info.key === 'string' && this.seen.key !== 'bb_seen:' + info.key) {
        this.seen = this.seenFor(info.key, this.seen.entries);
      }
      this.checkVersion(info.page_version);
      if (typeof info.revision === 'number') this.env.onRevision(info.revision);
    }

    /** @param {string|undefined} version */
    checkVersion(version) {
      this.env.clearTimeout(this.reloadTimer);
      this.reloadTimer = null;
      if (!this.env.pageVersion || !version) return;
      if (version === this.env.pageVersion) return;
      this.reloadTimer = this.env.setTimeout(() => this.reloadWhenIdle(),
        RELOAD_DELAY_MS + this.env.random() * RELOAD_SPREAD_MS);
    }

    reloadWhenIdle() {
      if (!this.queue.length) return this.env.reload?.();
      this.reloadTimer = this.env.setTimeout(() => this.reloadWhenIdle(), PROGRESS_MS);
    }

    /** @param {StreamSource} source */
    promote(source) {
      if (source !== this.pending) return;
      const previous = this.source;
      this.source = source;
      this.pending = null;
      if (previous) {
        previous.close();
        this.env.onFeed({ type: 'chat_reset', data: {} });
      }
    }

    /** @param {OverlayAlert} alert */
    receive(alert) {
      const expiresMs = Date.parse(alert.expires_at);
      const reason = this.rejection(alert.event_id, expiresMs);
      if (reason) {
        this.http.ack(alert.handle, reason);
        return;
      }
      this.queued.add(alert.event_id);
      this.queue.push({ alert: alert, expiresMs: expiresMs, started: false, finished: false });
      this.pump();
    }

    /** @param {string} id @param {number} expiresMs */
    rejection(id, expiresMs) {
      if (this.queued.has(id) || this.seen.has(id)) return 'duplicate';
      return expiresMs <= this.serverNow() ? 'expired' : null;
    }

    pump() {
      if (this.busy || this.queue.length === 0) return;
      const item = this.queue[0];
      if (item.expiresMs <= this.serverNow()) {
        this.queue.shift();
        this.queued.delete(item.alert.event_id);
        this.http.ack(item.alert.handle, 'expired');
        this.pump();
        return;
      }
      this.busy = true;
      this.env.onAlert(item.alert, {
        started: (reason) => this.markStarted(item, reason || 'played'),
        done: () => this.complete(item),
        expired: () => item.expiresMs <= this.serverNow()
      });
    }

    /** @param {QueuedAlert} item @param {AckReason} reason */
    markStarted(item, reason) {
      if (item.started || this.queue[0] !== item) return;
      item.started = true;
      this.seen.add(item.alert.event_id, item.expiresMs);
      if (item.alert.handle) this.http.ack(item.alert.handle, reason);
    }

    /** @param {QueuedAlert} item */
    complete(item) {
      if (item.finished) return;
      item.finished = true;
      if (this.queue[0] !== item) return;
      this.queue.shift();
      this.queued.delete(item.alert.event_id);
      this.busy = false;
      this.pump();
    }

    scheduleProgress() {
      this.progressTimer = this.env.setTimeout(() => {
        this.checkStream(this.source);
        this.checkStream(this.pending);
        this.http.progress(this.queue.filter((item) => !item.started && item.alert.handle).map((item) => item.alert.handle));
        this.scheduleProgress();
      }, PROGRESS_MS);
    }
  }

  class HeaderEventSource {
    /** @param {string} url @param {Record<string,string>|undefined} headers */
    constructor(url, headers) {
      /** @type {Record<string,StreamListener[]>} */
      this.listeners = Object.create(null);
      /** @type {(() => void)|null} */
      this.onerror = null;
      this.closed = false;
      this.controller = new AbortController();
      this.run(url, headers);
    }

    /** @param {string} name @param {StreamListener} listener */
    addEventListener(name, listener) {
      (this.listeners[name] = this.listeners[name] || []).push(listener);
    }

    close() {
      this.closed = true;
      this.controller.abort();
    }

    /** @param {string} url @param {Record<string,string>|undefined} headers */
    async run(url, headers) {
      try {
        /** @type {RequestInit} */
        const init = { headers: headers, cache: 'no-store', credentials: 'omit', redirect: 'error', signal: this.controller.signal };
        const response = await fetch(url, init);
        await this.read(this.reader(response));
      } catch (_) {}
      if (!this.closed && this.onerror) this.onerror();
    }

    /** @param {Response} response */
    reader(response) {
      if (response.status !== 200 || !response.body) throw new Error('stream refused');
      const mime = response.headers.get('content-type') || '';
      if (!/^text\/event-stream(?:;|$)/i.test(mime)) throw new Error('invalid stream');
      return response.body.pipeThrough(new TextDecoderStream()).getReader();
    }

    /** @param {ReadableStreamDefaultReader<string>} reader */
    async read(reader) {
      let buffer = '';
      for (;;) {
        const chunk = await reader.read();
        if (chunk.done) return;
        const blocks = (buffer + chunk.value).replace(/\r\n/g, '\n').split('\n\n');
        buffer = blocks.pop() || '';
        blocks.forEach((block) => this.dispatch(block));
      }
    }

    /** @param {string} block */
    dispatch(block) {
      let name = 'message';
      /** @type {string[]} */
      const data = [];
      block.split('\n').forEach((line) => {
        if (line.startsWith('event:')) name = line.slice(6).trim();
        else if (line.startsWith('data:')) data.push(line.slice(5).replace(/^ /, ''));
      });
      if (data.length === 0 || this.closed) return;
      const message = { data: data.join('\n') };
      (this.listeners[name] || []).forEach((listener) => listener(message));
    }
  }

  /** @param {OverlayEnv} env */
  const create = function createOverlayClient(env) {
    return new OverlayClient(env);
  };
  create.HeaderEventSource = HeaderEventSource;
  return create;
})();
