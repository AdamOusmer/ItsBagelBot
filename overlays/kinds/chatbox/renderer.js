/* Copyright (c) 2026 Adam Ousmer. All rights reserved. Proprietary. No license granted. See LICENSE.md. */
(() => {

  var fontStyle = {
    family: "System sans",
    size: 36,
    weight: 700,
    color: "#ffffff",
    stroke: 0,
    strokeColor: "#000000",
    shadow: 4,
    shadowColor: "#000000"
  };
  var field = (key, type, label) => ({ key, type, label });
  var num = (key, range, step = 1, label) => ({
    key,
    label,
    type: "number",
    min: range[0],
    max: range[1],
    step
  });
  var choice = (key, options, raw = false) => ({
    key,
    type: "select",
    options,
    raw
  });
  var seconds = (key, min = 0, max = 300) => num(key, [min, max], 0.1);

  var GRADIENTS = ["linear", "radial", "conic", "random"];
  var inRange = (value, min, max) => Number.isInteger(value) && Math.min(Math.max(value, min), max) === value;
  var overlayColor = /^#[0-9a-f]{6}$/i;
  function validStop(stop, index, stops) {
    if (typeof stop?.color !== "string" || !overlayColor.test(stop.color))
      return false;
    const previous = stops[index - 1]?.position ?? -1;
    return inRange(stop.position, 0, 100) && stop.position > previous;
  }
  function validStops(bg) {
    if (!Array.isArray(bg.stops) || !bg.stops.every(validStop))
      return false;
    if (bg.kind === "solid")
      return bg.stops.length === 1;
    if (bg.kind === "cover")
      return bg.stops.length === 0;
    return bg.stops.length >= 2 && GRADIENTS.includes(bg.kind);
  }
  function validBackground(bg) {
    if (!validStops(bg))
      return false;
    if (!inRange(bg.fade, 0, 100) || !inRange(bg.seed, 0, 4294967295))
      return false;
    return inRange(bg.opacity, 0, 100) && inRange(bg.angle, 0, 360);
  }
  function chatBackground(value) {
    if (!value || typeof value !== "object")
      return;
    const bg = value;
    if (bg.kind !== "cover" && validBackground(bg))
      return bg;
  }

  var directions = ["newest_first", "newest_last"];
  var chatAppearance = [
    choice("theme", ["clean", "bubbles", "boxed", "studio"]),
    choice("align", ["left", "right"]),
    num("spacing", [0, 60]),
    field("nativeColors", "boolean"),
    field("nameColor", "color"),
    field("badges", "boolean"),
    field("emotes", "boolean")
  ];
  var chatFields = [
    seconds("moderationDelay", 0, 30),
    num("count", [1, 100], 1, "lines"),
    seconds("fade"),
    choice("direction", directions),
    field("hideCommands", "boolean"),
    field("hideUsers", "list")
  ];
  var defaults = {
    align: "left",
    spacing: 6,
    moderationDelay: 0,
    count: 8,
    fade: 30,
    direction: "newest_last",
    hideCommands: true,
    hideUsers: [],
    badges: true,
    nameColor: "#a5df9a",
    nativeColors: true,
    emotes: true,
    theme: "clean",
    style: { ...fontStyle, size: 30, weight: 500 }
  };
  var typography = [
    choice("family", ["System sans", "System serif", "System mono", "DM Sans", "DM Mono", "Anna Luz Cut"], true),
    num("size", [6, 512]),
    num("weight", [100, 900], 100),
    field("color", "color"),
    num("stroke", [0, 40]),
    field("strokeColor", "color"),
    num("shadow", [0, 60]),
    field("shadowColor", "color")
  ];
  function completeSettings(settings) {
    return {
      ...defaults,
      ...settings,
      style: { ...defaults.style, ...settings.style },
      background: chatBackground(settings.background)
    };
  }

  function scatteredStops(stops, bg) {
    let seed = Number(bg.seed) >>> 0;
    function random() {
      seed = Math.imul(seed, 1664525) + 1013904223 >>> 0;
      return seed / 4294967296;
    }
    const fade = Math.max(0, Math.min(100, Number(bg.fade ?? 70)));
    return stops.map(function(stop) {
      const x = 8 + 0.54 * stop.position + random() * 30;
      const y = 5 + random() * 90;
      const radius = 28 + fade * 0.72;
      return { x, y, radius, core: 26 - fade * 0.26, color: stop.color };
    });
  }
  function scatterGradient(stops, bg) {
    const layers = scatteredStops(stops, bg).map(function({ x, y, radius, color, core }) {
      return "radial-gradient(ellipse " + radius + "% " + (radius + 24) + "% at " + x + "% " + y + "%, " + color + " " + core + "%, transparent 100%)";
    });
    return layers.reverse().join(",") + "," + stops[0].color;
  }
  function radialPaint(bg, colors) {
    const tilt = bg.angle * Math.PI / 180;
    const focus = 50 + 36 * Math.sin(tilt) + "% " + (50 - 36 * Math.cos(tilt)) + "%";
    return "radial-gradient(ellipse at " + focus + ", " + colors + ")";
  }
  function gradientPaint(bg, stops = bg.stops) {
    if (stops.length === 1)
      return stops[0].color;
    if (bg.kind === "random")
      return scatterGradient(stops, bg);
    const colors = stops.map(function(stop) {
      return stop.color + " " + stop.position + "%";
    }).join(",");
    if (bg.kind === "conic")
      return "conic-gradient(from " + bg.angle + "deg, " + colors + ")";
    if (bg.kind === "radial")
      return radialPaint(bg, colors);
    return "linear-gradient(" + bg.angle + "deg, " + colors + ")";
  }

  function instant(at) {
    return Date.parse(String(at).replace(/(\.\d{3})\d+/, "$1"));
  }
  var LATE_WINDOW_MS = 120000;
  var frozen = (value) => Object.freeze(value);
  var chatReset = frozen({ added: frozen([]), removed: true, reset: true });
  var isRecord = (value) => typeof value === "object" && value !== null && !Array.isArray(value);
  var isText = (value) => typeof value === "string" && value !== "";
  var hasUser = (fact) => isRecord(fact.user) && isText(fact.user.id);
  var shapes = {
    chat: (fact) => isText(fact.id) && hasUser(fact),
    message_deleted: (fact) => isText(fact.id),
    user_cleared: hasUser,
    chat_cleared: () => true
  };
  var stamped = (fact) => typeof fact.at === "string" && Number.isFinite(instant(fact.at));
  var shaped = (fact) => typeof fact.kind === "string" && matchesShape(fact.kind, fact);
  var matchesShape = (kind, fact) => Object.hasOwn(shapes, kind) && shapes[kind](fact);
  function isFact(value) {
    if (!isRecord(value) || value.v !== 1)
      return false;
    return stamped(value) && shaped(value);
  }
  var textOf = (value) => typeof value === "string" ? value : undefined;
  var partOf = (part) => frozen({ t: part.t === "emote" ? "emote" : "text", text: textOf(part.text), id: textOf(part.id) });
  var identityOf = (user) => frozen({ id: textOf(user.id), login: textOf(user.login), name: textOf(user.name), color: textOf(user.color) });
  function messageOf(value) {
    if (!isRecord(value))
      return;
    const parts = Array.isArray(value.parts) ? frozen(value.parts.filter(isRecord).map(partOf)) : undefined;
    return frozen({ text: textOf(value.text), parts });
  }
  function lineOf(fact, seq) {
    const { id, at, user, badges, message } = fact;
    const kept = Array.isArray(badges) ? frozen(badges.filter(isText)) : undefined;
    return frozen({ id, kind: "chat", at, user: identityOf(user), badges: kept, message: messageOf(message), seq });
  }
  function hiddenBy(markers, item, ms) {
    const user = markers.users.get(item.user?.id ?? "") ?? -Infinity;
    return markers.deleted.has(item.id) || ms <= Math.max(markers.cleared, user);
  }
  var fresh = (marker, horizon) => new Map([...marker].filter(([, ms]) => ms >= horizon));
  var byTime = (a, b) => a.ms - b.ms || a.line.seq - b.line.seq;
  var handlers = {
    chat: (draft, fact, ms) => draft.add(fact, ms),
    message_deleted: (draft, fact, ms) => draft.mark(draft.deleted, fact.id, ms),
    user_cleared: (draft, fact, ms) => draft.mark(draft.users, fact.user.id, ms),
    chat_cleared: (draft, _fact, ms) => draft.clear(ms)
  };

  class Draft {
    entries;
    ids;
    deleted;
    users;
    cleared;
    floor;
    latest;
    seq;
    removed = false;
    #start;
    #ordered = true;
    constructor(state) {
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
    fact(fact) {
      const ms = instant(fact.at);
      this.latest = Math.max(this.latest, ms);
      handlers[fact.kind](this, fact, ms);
    }
    add(fact, ms) {
      if (this.#rejects(fact, ms))
        return;
      this.seq += 1;
      this.ids.add(fact.id);
      if (ms < (this.entries.at(-1)?.ms ?? -Infinity))
        this.#ordered = false;
      this.entries.push({ line: lineOf(fact, this.seq), ms });
    }
    mark(marker, key, ms) {
      marker.set(key, Math.max(marker.get(key) ?? -Infinity, ms));
      this.#sweep();
    }
    clear(ms) {
      this.cleared = Math.max(this.cleared, ms);
      this.#sweep();
    }
    finish(limit) {
      if (!this.#ordered)
        this.entries.sort(byTime);
      const cut = Math.max(0, this.entries.length - limit);
      const evicted = this.entries[cut - 1];
      const entries = frozen(this.entries.slice(cut));
      const horizon = this.latest - LATE_WINDOW_MS;
      const state = frozen({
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
    #rejects(fact, ms) {
      if (this.ids.has(fact.id))
        return true;
      if (ms <= this.floor)
        return true;
      return ms < this.latest - LATE_WINDOW_MS || hiddenBy(this, fact, ms);
    }
    #sweep() {
      this.removed = true;
      const kept = this.entries.filter(({ line, ms }) => !hiddenBy(this, line, ms));
      this.entries.splice(0, this.entries.length, ...kept);
    }
  }

  class ChatProjection {
    state;
    static empty = new ChatProjection(frozen({
      entries: frozen([]),
      deleted: new Map,
      users: new Map,
      cleared: -Infinity,
      floor: -Infinity,
      latest: -Infinity,
      seq: 0
    }));
    constructor(state) {
      this.state = state;
      Object.freeze(this);
    }
    get lines() {
      return this.state.entries.map(({ line }) => line);
    }
    apply(items, limit) {
      const draft = new Draft(this.state);
      items.filter(isFact).forEach((fact) => draft.fact(fact));
      const { state, change } = draft.finish(limit);
      return { projection: new ChatProjection(state), change };
    }
    hidden(item) {
      return hiddenBy(this.state, item, instant(item.at));
    }
  }

  class ChatFeed {
    count;
    live = ChatProjection.empty;
    constructor(count) {
      this.count = count;
    }
    batch(payload) {
      const items = Array.isArray(payload?.items) ? payload.items : [];
      const { projection, change } = this.live.apply(items, this.count);
      this.live = projection;
      return change;
    }
    resetChat() {
      this.live = ChatProjection.empty;
      return chatReset;
    }
  }

  class ModerationDelay {
    seconds;
    #pending = [];
    constructor(seconds) {
      this.seconds = seconds;
    }
    receive(change, chat, now) {
      if (change.reset)
        this.#pending = [];
      else if (change.removed)
        this.#pending = this.#pending.filter(({ line }) => !chat.hidden(line));
      const due = now + this.seconds * 1000;
      for (const line of change.added)
        this.#pending.push({ due, line });
    }
    get nextDue() {
      return this.#pending[0]?.due;
    }
    release(now) {
      if (!this.#pending.length || this.#pending[0].due > now)
        return;
      let count = 1;
      while (count < this.#pending.length && this.#pending[count].due <= now)
        count++;
      return this.#pending.splice(0, count).map(({ line }) => line);
    }
  }

  var stacks = {
    "System sans": "system-ui, sans-serif",
    "System serif": "Georgia, serif",
    "System mono": "ui-monospace, monospace"
  };
  function node(type, className = "", text = "") {
    const element = document.createElement(type);
    element.className = className;
    element.textContent = text;
    return element;
  }
  function applyFont(host, style) {
    host.style.fontFamily = stacks[style.family] ?? JSON.stringify(style.family) + ", system-ui, sans-serif";
    host.style.fontSize = `${style.size}px`;
    host.style.fontWeight = String(style.weight);
    host.style.color = style.color;
    host.style.setProperty("-webkit-text-stroke", `${style.stroke}px ${style.strokeColor}`);
    host.style.textShadow = style.shadow ? `0 1px ${style.shadow}px ${style.shadowColor}` : "none";
  }
  function emoteURL(id) {
    if (!id || !/^[a-zA-Z0-9_-]+$/.test(id))
      return;
    return `https://static-cdn.jtvnw.net/emoticons/v2/${id}/default/dark/2.0`;
  }
  function badgeURL(id) {
    if (!/^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(id))
      return;
    return `https://static-cdn.jtvnw.net/badges/v1/${id}/2`;
  }
  function messageRuns(message) {
    const { parts, text } = message ?? {};
    if (!parts?.length)
      return [{ text: text ?? "" }];
    return parts.map((part) => part.t === "emote" ? { text: part.text ?? "", url: emoteURL(part.id) } : { text: part.text ?? "" });
  }
  function messageNodes(message) {
    return messageRuns(message).map((run) => {
      if (!run.url)
        return document.createTextNode(run.text);
      const img = node("img", "obs-chat-emote");
      img.src = run.url;
      img.alt = run.text;
      return img;
    });
  }
  var roles = {
    broadcaster: { label: "Broadcaster", path: "M2 6l6 5 4-8 4 8 6-5-3 13H5z" },
    moderator: {
      label: "Moderator",
      path: "M12 2l9 4v6c0 4-4 8-9 10-5-2-9-6-9-10V6z M10.5 16l7-7L16 7.5 10.5 13 8 10.5 6.5 12z"
    },
    vip: { label: "VIP", path: "M6 4h12l5 6-11 11L1 10z M6 9h12l-2-2H8z" },
    subscriber: { label: "Subscriber", path: "M12 1l3.3 7 7.7 1-5.6 5.5 1.4 7.5-6.8-3.7L5.2 22l1.4-7.5L1 9l7.7-1z" },
    founder: { label: "Founder", path: "M12 1Q13 11 23 12Q13 13 12 23Q11 13 1 12Q11 11 12 1" }
  };
  function badge(role) {
    const url = badgeURL(role);
    if (url) {
      const image = node("img", "obs-chat-badge-image");
      image.src = url;
      image.alt = "";
      return [image];
    }
    const entry = Object.hasOwn(roles, role) ? roles[role] : undefined;
    if (!entry)
      return [];
    const glyph = node("span", `obs-chat-badge obs-chat-role-${role}`);
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    const path = document.createElementNS(svg.namespaceURI, "path");
    path.setAttribute("d", entry.path);
    path.setAttribute("fill-rule", "evenodd");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.append(path);
    glyph.append(svg);
    glyph.setAttribute("role", "img");
    glyph.title = entry.label;
    glyph.setAttribute("aria-label", entry.label);
    return [glyph];
  }
  function authorName({ user = {} }, settings) {
    const label = user.name || user.login || "";
    const name = node("strong", "obs-chat-name", settings.theme === "studio" ? label : label + ": ");
    const color = user.color ?? "";
    name.style.color = settings.nativeColors && /^#[0-9a-f]{6}$/i.test(color) ? color : settings.nameColor;
    return name;
  }
  function chatLine(event, settings) {
    const line = node("div", `obs-chat-line obs-chat-${settings.theme}`);
    const name = authorName(event, settings);
    const message = settings.emotes ? messageNodes(event.message) : [document.createTextNode(event.message?.text ?? "")];
    const badges = settings.badges ? (event.badges ?? []).flatMap(badge) : [];
    if (settings.theme === "studio") {
      const author = node("div", "obs-chat-author");
      author.append(...badges, name);
      line.append(author, ...message);
    } else {
      line.append(...badges, name, ...message);
    }
    return line;
  }
  function chatAllowed(event, settings) {
    if (settings.hideCommands && event.message?.text?.trimStart().startsWith("!"))
      return false;
    const id = event.user?.id;
    return !id || !settings.hideUsers.some((user) => user.trim() === id);
  }

  class Chatbox {
    #feed;
    #delay;
    #pending;
    #rows = [];
    #nodes = new Map;
    #expires;
    #paint;
    settings;
    host = node("div", "obs-chatbox");
    constructor(root, config) {
      const settings = this.settings = completeSettings(config);
      this.#feed = new ChatFeed(settings.count);
      this.#delay = new ModerationDelay(settings.moderationDelay);
      const host = this.host;
      applyFont(host, settings.style);
      const bg = settings.background;
      host.style.setProperty("--chat-fill", bg ? gradientPaint(bg) : null);
      host.style.setProperty("--chat-alpha", bg ? String(bg.opacity / 100) : null);
      host.style.setProperty("--chat-spacing", settings.spacing + "px");
      host.classList.toggle("obs-chat-right", settings.align === "right");
      host.classList.toggle("obs-chat-custom", !!bg);
      host.classList.toggle("obs-chat-bottom", settings.direction === "newest_last");
      root.replaceChildren(host);
    }
    receive(batch) {
      const change = batch ? this.#feed.batch(batch) : this.#feed.resetChat();
      if (change.removed) {
        this.#rows = this.#rows.filter((row) => !change.reset && !this.#feed.live.hidden(row.line));
        this.#schedule();
      }
      this.#delay.receive(change, this.#feed.live, performance.now());
      this.#flush();
    }
    #flush() {
      const now = performance.now();
      const ready = this.#delay.release(now);
      if (ready)
        this.append(ready);
      const due = this.#delay.nextDue;
      if (due === undefined || this.#pending !== undefined)
        return;
      this.#pending = setTimeout(() => {
        this.#pending = undefined;
        this.#flush();
      }, Math.max(0, due - now));
    }
    append(lines) {
      const now = Date.now();
      for (const line of lines) {
        if (!chatAllowed(line, this.settings))
          continue;
        const ms = this.settings.moderationDelay ? now : instant(line.at);
        this.#rows.push({ key: line.id, line, ms });
      }
      this.#rows = this.#rows.sort((a, b) => a.ms - b.ms).slice(-this.settings.count);
      this.#schedule();
    }
    dispose() {
      if (this.#paint !== undefined)
        cancelAnimationFrame(this.#paint);
      clearTimeout(this.#expires);
      clearTimeout(this.#pending);
      this.host.remove();
    }
    #schedule() {
      if (this.#paint !== undefined)
        return;
      this.#paint = requestAnimationFrame(() => {
        this.#paint = undefined;
        this.#render(Date.now());
      });
    }
    #render(now) {
      clearTimeout(this.#expires);
      const rows = this.#window(now);
      this.#reconcile(rows);
      if (!this.settings.fade || !rows.length)
        return;
      const oldest = this.settings.direction === "newest_first" ? rows[rows.length - 1] : rows[0];
      const delay = oldest.ms + this.settings.fade * 1000 - now;
      this.#expires = setTimeout(() => this.#schedule(), Math.max(1, delay));
    }
    #window(now) {
      const { fade, count, direction } = this.settings;
      const start = fade === 0 ? -Infinity : now - fade * 1000;
      const rows = this.#rows.filter((row) => row.ms > start).slice(-count);
      return direction === "newest_first" ? rows.reverse() : rows;
    }
    #prune(rows) {
      const keys = new Set(rows.map((row) => row.key));
      for (const [key, element] of this.#nodes) {
        if (!keys.has(key))
          this.#drop(key, element);
      }
    }
    #reconcile(rows) {
      this.#prune(rows);
      let cursor = this.host.firstElementChild;
      for (const row of rows) {
        const element = this.#nodes.get(row.key) ?? this.#create(row);
        if (element === cursor)
          cursor = element.nextElementSibling;
        else
          this.host.insertBefore(element, cursor);
      }
    }
    #create(row) {
      const element = chatLine(row.line, this.settings);
      this.#nodes.set(row.key, element);
      return element;
    }
    #drop(key, element) {
      element.remove();
      this.#nodes.delete(key);
    }
  }

  Object.assign(window, { BagelChatbox: Chatbox });
})();
