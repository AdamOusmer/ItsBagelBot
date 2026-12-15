// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (page) {
  const DIRS = ['top', 'bottom', 'left', 'right'];
  const ALIGNS = ['start', 'center', 'end'];
  const DEFAULT_STYLE = 'classic';
  const ENTRANCE_MS = 1120;
  const EXIT_MS = 760;
  const REDUCED_IN_MS = 650;
  const REDUCED_OUT_MS = 550;
  const FIRST_DELAY_MS = 3000;
  const PREVIEW_DELAY_MS = 400;
  const PREVIEW_GAP_MS = 900;

  const params = page.params;
  const badgeCatalog = params.get('preview') === '1' && params.get('catalog') === '1';
  const slot = document.getElementById('slot');
  const styles = new Map();

  let config = { style: DEFAULT_STYLE, every: 15, show: 8, dirs: DIRS.slice(), align: 'end' };
  let premium = false;
  let activeAnims = [];
  let activeTimers = [];
  let cycleIndex = 0;
  let nextTimer = 0;
  let previewHidden = false;
  let fontsReady = false;

  function clampNumber(value, min, max, fallback) {
    const n = typeof value === 'string' && value.trim() !== '' ? Number(value) : value;
    if (typeof n !== 'number' || !Number.isFinite(n)) return fallback;
    return Math.min(max, Math.max(min, Math.round(n)));
  }

  function pickDirs(list, fallback) {
    if (!Array.isArray(list)) return fallback;
    const picked = [];
    list.forEach(function (entry) {
      const dir = String(entry).trim().toLowerCase();
      if (DIRS.includes(dir) && !picked.includes(dir)) picked.push(dir);
    });
    return picked.length > 0 ? picked : fallback;
  }

  function pickAlign(value, fallback) {
    const align = String(value).trim().toLowerCase();
    return ALIGNS.includes(align) ? align : fallback;
  }

  function sanitize(raw, base) {
    return {
      style: styles.has(raw.style) ? raw.style : DEFAULT_STYLE,
      every: clampNumber(raw.every_minutes, 5, 120, base.every),
      show: clampNumber(raw.show_seconds, 6, 20, base.show),
      dirs: pickDirs(raw.directions, base.dirs),
      align: pickAlign(raw.align, base.align)
    };
  }

  function registerStyle(id, entry) {
    styles.set(id, entry);
  }

  function badge() {
    return styles.get(config.style);
  }

  function trackAnim(anim) {
    activeAnims.push(anim);
    return anim;
  }

  function trackTimer(fn, ms) {
    activeTimers.push(window.setTimeout(fn, ms));
  }

  function clearRun() {
    activeTimers.forEach(function (id) { window.clearTimeout(id); });
    activeTimers = [];
    activeAnims.forEach(function (anim) { anim.cancel(); });
    activeAnims = [];
    slot.querySelectorAll('[style]').forEach(function (node) {
      node.style.opacity = '';
      node.style.transform = '';
    });
    slot.style.opacity = '0';
  }

  function isMirrored(dir) {
    const horizontalEdge = dir === 'top' || dir === 'bottom';
    return dir === 'right' || (horizontalEdge && config.align === 'end');
  }

  function axisOf(dir, mirrored) {
    if (dir === 'top' || dir === 'bottom') {
      const m = mirrored ? -1 : 1;
      const v = dir === 'bottom' ? 1 : -1;
      return { x: m, y: v, r: m * v, vertical: true };
    }
    const s = dir === 'right' ? 1 : -1;
    return { x: s, y: 1, r: s, vertical: false };
  }

  function nextDir() {
    const dir = config.dirs[cycleIndex % config.dirs.length];
    cycleIndex = (cycleIndex + 1) % config.dirs.length;
    return dir;
  }

  function placement(dir) {
    const mirrored = isMirrored(dir);
    slot.className = 'slot dir-' + dir + ' align-' + config.align + (mirrored ? ' is-mirrored' : '');
    return { dir: dir, mirrored: mirrored, sign: mirrored ? -1 : 1, axis: axisOf(dir, mirrored) };
  }

  function fadeSlot(from, to, ms, easing) {
    trackAnim(slot.animate([{ opacity: from }, { opacity: to }], { duration: ms, easing: easing, fill: 'forwards' }));
  }

  function setBadge() {
    slot.dataset.style = config.style;
    const entry = badge();
    if (entry.dress) entry.dress(premium);
  }

  function rest() {
    const entry = badge();
    if (entry.still) entry.still(premium);
  }

  function paintSymbol(isPremium) {
    const tier = isPremium ? 'premium' : 'standard';
    slot.querySelector('.symbol').src = '/powered/assets/' + tier + (page.reduced() ? '.svg' : '-256.gif');
  }

  function runSignature(p, showMs) {
    const axis = p.axis;
    const offset = axis.vertical ? 'translateY(' + axis.y * 80 + 'px)' : 'translateX(' + axis.x * 80 + 'px)';
    const frames = [{ transform: offset, opacity: 0 }, { transform: 'none', opacity: 1 }];
    trackAnim(slot.animate(frames, { duration: ENTRANCE_MS, easing: 'cubic-bezier(.16,1,.3,1)', fill: 'both' }));
    trackTimer(function () {
      trackAnim(slot.animate(frames, { direction: 'reverse', duration: EXIT_MS, easing: 'ease-out', fill: 'forwards' }));
      trackTimer(clearRun, EXIT_MS + 40);
    }, ENTRANCE_MS + showMs);
    return ENTRANCE_MS + showMs + EXIT_MS;
  }

  function runReduced(showMs) {
    rest();
    fadeSlot(0, 1, REDUCED_IN_MS, 'ease-out');
    trackTimer(function () {
      fadeSlot(1, 0, REDUCED_OUT_MS, 'ease-in');
      trackTimer(clearRun, REDUCED_OUT_MS + 40);
    }, REDUCED_IN_MS + showMs);
    return REDUCED_IN_MS + showMs + REDUCED_OUT_MS;
  }

  function play(dir) {
    clearRun();
    setBadge();
    const p = placement(DIRS.includes(dir) ? dir : nextDir());
    const showMs = config.show * 1000;
    return page.reduced() ? runReduced(showMs) : badge().run(p, showMs);
  }

  function later(fn, ms) {
    window.clearTimeout(nextTimer);
    nextTimer = window.setTimeout(fn, Math.max(0, ms));
  }

  function applyDocument(body) {
    if (premium && body.premium !== true) clearRun();
    config = sanitize(body.document.config || {}, config);
    premium = body.premium === true;
  }

  function liveCycle() {
    const runMs = play(undefined);
    page.shown();
    later(liveCycle, config.every * 60000);
    return runMs;
  }

  function previewCycle() {
    const runMs = play(undefined);
    later(previewCycle, runMs + PREVIEW_GAP_MS);
  }

  function startPreviewCycle() {
    fontsReady = true;
    if (!previewHidden) later(previewCycle, PREVIEW_DELAY_MS);
  }

  function startPreview() {
    config = sanitize({ style: params.get('style'), show_seconds: params.get('show'), directions: (params.get('from') || '').split(','), align: params.get('align') }, config);
    premium = window.parent !== window && params.get('premium') === '1';
    if (badgeCatalog) {
      setBadge();
      page.fit();
      slot.style.opacity = '1';
      rest();
      return;
    }
    document.fonts.ready.then(startPreviewCycle);
  }

  function showPreview(shown) {
    previewHidden = !shown;
    window.clearTimeout(nextTimer);
    clearRun();
    if (shown && fontsReady) later(previewCycle, PREVIEW_DELAY_MS);
  }

  const powered = page.register('powered', {
    running: false,
    previewKey: '1',
    start: function (body) {
      applyDocument(body);
      if (this.running) return;
      this.running = true;
      later(liveCycle, FIRST_DELAY_MS);
    },
    test: function () {
      if (this.running && !activeTimers.length) play(config.dirs[cycleIndex % config.dirs.length]);
    },
    playNow: function () {
      return this.running ? liveCycle() : undefined;
    },
    stop: function () {
      this.running = false;
      window.clearTimeout(nextTimer);
      clearRun();
    },
    preview: startPreview,
    visible: function (shown) {
      if (!badgeCatalog) showPreview(shown);
    },
    scale: function (scale) {
      return badgeCatalog ? page.studioScale(slot, slot.offsetWidth, slot.offsetHeight) : scale;
    }
  });
  powered.registerStyle = registerStyle;
  powered.kit = {
    ENTRANCE_MS: ENTRANCE_MS,
    EXIT_MS: EXIT_MS,
    slot: slot,
    premium: function () { return premium; },
    track: trackAnim,
    later: trackTimer,
    clearRun: clearRun,
    signature: runSignature,
    symbol: paintSymbol
  };

  window.__powered = {
    play: function (dir) {
      play(typeof dir === 'string' ? dir.trim().toLowerCase() : undefined);
    }
  };
})(overlayPage);
