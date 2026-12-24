// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

/** @typedef {{protocol?: number, heartbeat_ms?: number, now?: number, key?: string, revision?: number, page_version?: string}} OverlayReady */
/** @typedef {{event_id: string, kind: string, handle: string, expires_at: string, data: Record<string, unknown>}} OverlayAlert */
/** @typedef {{current?: object|null, up_next?: object[]|null, playing?: boolean, at?: number, requests_enabled?: boolean, progress_ms?: number}} OverlaySongs */
/** @typedef {{type: 'songs', data: OverlaySongs}|{type: 'mcsr', data: Record<string, unknown>}|{type: 'chat', data: {items: object[]}}|{type: 'pet', data: {acts: object[]}}} StreamFeed */
/** @typedef {StreamFeed|{type: 'chat_reset', data: Record<string, never>}} FeedEvent */
/** @typedef {{type: 'ready', data: OverlayReady}|{type: 'heartbeat'|'revision', data: number}|{type: 'reconnect', data: {after_ms: number}}|{type: 'alert', data: OverlayAlert}|{type: 'support', data: {command: 'test'|'refresh'|'bypass'}}|StreamFeed} OverlayEvent */
var OverlayProtocol = (function () {
  const version = 1;
  /** @param {unknown} v @returns {v is Record<string,unknown>} */
  const record = (v) => v !== null && typeof v === 'object' && !Array.isArray(v);
  /** @param {unknown} v @returns {v is string} */
  const text = (v) => typeof v === 'string' && v.length > 0;
  /** @param {unknown} v @returns {v is number} */
  const natural = (v) => typeof v === 'number' && Number.isSafeInteger(v) && v >= 0;

  /** @param {unknown} value @returns {value is number} */
  function interval(value) {
    return natural(value) && value <= 60000;
  }

  /** @param {unknown} v */
  function ready(v) {
    if (!record(v)) return false;
    if (Object.keys(v).length === 0) return true;
    if (!readyFields(v)) return false;
    if (v.protocol === undefined) return v.heartbeat_ms === undefined;
    return negotiated(v);
  }

  /** @param {Record<string,unknown>} v */
  function negotiated(v) {
    return v.protocol === version && text(v.key) && natural(v.now) &&
      interval(v.heartbeat_ms) && v.heartbeat_ms > 0;
  }

  /** @param {unknown} v */
  function alert(v) {
    if (!record(v)) return false;
    if (!text(v.event_id) || !text(v.handle)) return false;
    if (!text(v.kind) || !record(v.data)) return false;
    return text(v.expires_at) && Number.isFinite(Date.parse(v.expires_at));
  }

  /** @param {unknown} v */
  const flag = (v) => typeof v === 'boolean';
  /** @param {unknown} v */
  const rows = (v) => Array.isArray(v) && v.every(record);
  /** @param {Record<string, (v:unknown) => boolean>} fields */
  function shape(fields) {
    const keys = Object.keys(fields);
    /** @param {unknown} value */
    return (value) => {
      if (!record(value)) return false;
      let matched = false;
      for (const key of keys) {
        if (!(key in value)) continue;
        if (!fields[key](value[key])) return false;
        matched = true;
      }
      return matched;
    };
  }

  const readyFields = shape({ key: text, now: natural, revision: natural, page_version: text });

  /** @param {unknown} v */
  const string = (v) => typeof v === 'string';
  /** @param {(value: unknown) => boolean} validate */
  function nullableList(validate) {
    /** @param {unknown} value */
    return (value) => value === null || (Array.isArray(value) && value.every(validate));
  }

  const song = shape({
    id: string, title: string, image: string, requester: string, duration_ms: natural,
    artists: nullableList(string)
  });

  const songs = shape({
    current: (v) => v === null || song(v),
    up_next: nullableList(song),
    at: natural, playing: flag, requests_enabled: flag, progress_ms: natural
  });

  /** @type {Set<unknown>} */
  const commands = new Set(['test', 'refresh', 'bypass']);

  /** @type {Map<string, (v:unknown) => boolean>} */
  const validators = new Map([
    ['ready', ready],
    ['support', (v) => record(v) && commands.has(v.command)],
    ['heartbeat', natural],
    ['revision', natural],
    ['reconnect', (v) => record(v) && interval(v.after_ms)],
    ['alert', alert],
    ['songs', songs],
    ['mcsr', (v) => record(v) && (v.active === false || (v.active === true && Number.isSafeInteger(v.elo) &&
      Number.isSafeInteger(v.elo_change) && natural(v.wins) && natural(v.loses) && natural(v.played) &&
      natural(v.best_ms) && (v.recent === null || (Array.isArray(v.recent) && v.recent.every(match =>
        record(match) && text(match.outcome) && Number.isSafeInteger(match.change))))))],
    ['chat', (v) => record(v) && rows(v.items)],
    ['pet', (v) => record(v) && rows(v.acts)]
  ]);

  /** @param {string} type @param {string} raw @returns {OverlayEvent|null} */
  function decode(type, raw) {
    const validate = validators.get(type);
    if (!validate) return null;
    try {
      const data = JSON.parse(raw);
      return validate(data) ? /** @type {OverlayEvent} */ ({ type, data }) : null;
    } catch (_) {
      return null;
    }
  }

  return Object.freeze({ version, names: Object.freeze(Array.from(validators.keys())), decode });
})();
