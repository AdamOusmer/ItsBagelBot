// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (page) {
  const DIRS = ['top', 'bottom', 'left', 'right'];
  const ALIGNS = ['start', 'center', 'end'];
  const ENTRANCE_MS = 1120;
  const EXIT_MS = 760;
  const REDUCED_IN_MS = 650;
  const REDUCED_OUT_MS = 550;
  const FLIP_AT_MS = 1090;
  const FLIP_MS = 900;
  const GLINT_DELAY_MS = 430;
  const GLINT_MS = 520;
  const FIRST_DELAY_MS = 3000;
  const PREVIEW_DELAY_MS = 400;
  const PREVIEW_GAP_MS = 900;

  const VERTICAL_IN = [
    [0, 0, 195, 0.82, 1.24, 0, 0, 'cubic-bezier(0.16, 1, 0.3, 1)'],
    [0.13, 0, 108, 0.8, 1.28, -4, 1, 'cubic-bezier(0.22, 0.88, 0.36, 1)'],
    [0.35, 12, -36, 0.92, 1.12, -8, 1, 'cubic-bezier(0.55, 0.06, 0.72, 0.92)'],
    [0.55, 0, 6, 1.15, 0.86, 4, 1, 'cubic-bezier(0.24, 0.92, 0.38, 1)'],
    [0.73, 0, -8, 0.95, 1.06, -2, 1, 'ease-in-out'],
    [0.87, 0, 2, 1.03, 0.97, 0.8, 1, 'ease-out'],
    [1, 0, 0, 1, 1, 0, 1, 'linear']
  ];
  const HORIZONTAL_IN = [
    [0, 195, 20, 1.24, 0.82, 14, 0, 'cubic-bezier(0.16, 1, 0.3, 1)'],
    [0.14, 96, -6, 1.26, 0.8, 6, 1, 'cubic-bezier(0.22, 0.88, 0.36, 1)'],
    [0.36, -30, -28, 1.08, 0.94, -9, 1, 'cubic-bezier(0.55, 0.06, 0.72, 0.92)'],
    [0.56, 6, 5, 0.87, 1.14, 4, 1, 'cubic-bezier(0.24, 0.92, 0.38, 1)'],
    [0.74, -6, -4, 1.05, 0.95, -2, 1, 'ease-in-out'],
    [0.88, 2, 1, 0.98, 1.02, 0.6, 1, 'ease-out'],
    [1, 0, 0, 1, 1, 0, 1, 'linear']
  ];
  const VERTICAL_OUT = [
    [0, 0, 0, 1, 1, 0, 1, 'cubic-bezier(0.3, 0, 0.4, 1)'],
    [0.24, 0, -14, 0.93, 1.1, -5, 1, 'cubic-bezier(0.55, 0.04, 0.82, 0.25)'],
    [0.42, 0, 8, 1.1, 0.9, 2, 1, 'cubic-bezier(0.55, 0, 0.9, 0.4)'],
    [0.88, 10, 155, 0.84, 1.24, 8, 0.9, 'linear'],
    [1, 0, 198, 0.82, 1.26, 10, 0, 'linear']
  ];
  const HORIZONTAL_OUT = [
    [0, 0, 0, 1, 1, 0, 1, 'cubic-bezier(0.3, 0, 0.4, 1)'],
    [0.24, -14, -8, 0.93, 1.09, -5, 1, 'cubic-bezier(0.55, 0.04, 0.82, 0.25)'],
    [0.44, 8, 4, 1.1, 0.9, 3, 1, 'cubic-bezier(0.55, 0, 0.9, 0.4)'],
    [0.88, 155, 14, 1.24, 0.84, 10, 0.9, 'linear'],
    [1, 198, 22, 1.26, 0.82, 14, 0, 'linear']
  ];
  const COIN_FLIP = [
    [0, 0, 0, 1, 1, 'cubic-bezier(0.3, 0, 0.4, 1)'],
    [0.12, 2, -14, 0.98, 1.02, 'cubic-bezier(0.2, 0.7, 0.3, 1)'],
    [0.58, -14, 198, 1.06, 1.06, 'cubic-bezier(0.4, 0, 0.6, 1)'],
    [0.76, -2, 174, 1.01, 1.01, 'ease-in-out'],
    [0.89, 0.5, 182, 0.995, 0.995, 'ease-out'],
    [1, 0, 180, 1, 1, 'linear']
  ];

  const params = page.params;
  const badgeCatalog = params.get('preview') === '1' && params.get('catalog') === '1';
  const byId = function (id) { return document.getElementById(id); };
  const slot = byId('slot');
  const badgeFloat = byId('badgeFloat');
  const plate = byId('plate');
  const plateSheen = byId('plateSheen');
  const eyebrow = byId('eyebrow');
  const wordmark = byId('wordmark');
  const urlLine = byId('url');
  const popRing = byId('popRing');
  const medallionShell = byId('medallionShell');
  const halo = byId('halo');
  const medallionBob = byId('medallionBob');
  const coin = byId('coin');
  const coinGlint = byId('coinGlint');
  const resettable = [plate, eyebrow, wordmark, urlLine, medallionShell, halo, popRing, plateSheen, coin, coinGlint];

  let config = { every: 15, show: 8, dirs: DIRS.slice(), align: 'end' };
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
      every: clampNumber(raw.every_minutes, 5, 120, base.every),
      show: clampNumber(raw.show_seconds, 6, 20, base.show),
      dirs: pickDirs(raw.directions, base.dirs),
      align: pickAlign(raw.align, base.align)
    };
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
    resettable.forEach(function (node) {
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

  function medallionFrames(rows, axis) {
    return rows.map(function (row) {
      return {
        offset: row[0],
        transform: 'translate3d(' + row[1] * axis.x + 'px, ' + row[2] * axis.y + 'px, 0) scale(' + row[3] + ', ' + row[4] + ') rotate(' + row[5] * axis.r + 'deg)',
        opacity: row[6],
        easing: row[7]
      };
    });
  }

  function coinFrames(sign) {
    return COIN_FLIP.map(function (row) {
      return {
        offset: row[0],
        transform: 'translate3d(0px, ' + row[1] + 'px, 0) rotateY(' + row[2] * sign + 'deg) scale(' + row[3] + ', ' + row[4] + ')',
        easing: row[5]
      };
    });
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

  function runReduced(showMs) {
    halo.style.opacity = '0.78';
    popRing.style.opacity = '0';
    plateSheen.style.opacity = '0';
    coin.style.transform = premium ? 'rotateY(180deg)' : '';
    fadeSlot(0, 1, REDUCED_IN_MS, 'ease-out');
    trackTimer(function () {
      fadeSlot(1, 0, REDUCED_OUT_MS, 'ease-in');
      trackTimer(clearRun, REDUCED_OUT_MS + 40);
    }, REDUCED_IN_MS + showMs);
    return REDUCED_IN_MS + showMs + REDUCED_OUT_MS;
  }

  function enterMedallion(p) {
    trackAnim(medallionShell.animate(
      medallionFrames(p.axis.vertical ? VERTICAL_IN : HORIZONTAL_IN, p.axis),
      { duration: 740, fill: 'both' }
    ));

    trackAnim(halo.animate(
      [
        { offset: 0, transform: 'scale(0.36)', opacity: 0, easing: 'cubic-bezier(0.2, 0.9, 0.3, 1)' },
        { offset: 0.45, transform: 'scale(1.16)', opacity: 0.96, easing: 'ease-in-out' },
        { offset: 1, transform: 'scale(1)', opacity: 0.82 }
      ],
      { delay: 240, duration: 640, fill: 'both' }
    ));

    trackAnim(popRing.animate(
      [
        { offset: 0, transform: 'scale(0.84)', opacity: 0, easing: 'cubic-bezier(0.16, 1, 0.3, 1)' },
        { offset: 0.24, transform: 'scale(1.06)', opacity: 0.72, easing: 'ease-out' },
        { offset: 1, transform: 'scale(1.48)', opacity: 0 }
      ],
      { delay: 410, duration: 560, fill: 'both' }
    ));
  }

  function textIn(node, from, to, timing) {
    trackAnim(node.animate(
      [
        { transform: from, opacity: 0 },
        { transform: to, opacity: 1 }
      ],
      { delay: timing[0], duration: timing[1], easing: timing[2], fill: 'both' }
    ));
  }

  function enterPlate(sign) {
    trackAnim(plate.animate(
      [
        { offset: 0, transform: 'translate3d(' + (sign * -106) + '%, 0, 0) scale(0.92, 0.96)', opacity: 0, easing: 'cubic-bezier(0.16, 1, 0.3, 1)' },
        { offset: 0.12, transform: 'translate3d(' + (sign * -80) + '%, 0, 0) scale(0.98, 0.98)', opacity: 1, easing: 'cubic-bezier(0.2, 0.95, 0.35, 1)' },
        { offset: 0.58, transform: 'translate3d(' + (sign * 4.5) + '%, 0, 0) scale(1.03, 0.985)', opacity: 1, easing: 'ease-in-out' },
        { offset: 0.8, transform: 'translate3d(' + (sign * -1.4) + '%, 0, 0) scale(0.992, 1.008)', opacity: 1, easing: 'ease-out' },
        { offset: 1, transform: 'translate3d(0%, 0, 0) scale(1, 1)', opacity: 1 }
      ],
      { delay: 390, duration: 620, fill: 'both' }
    ));

    const rest = 'translate3d(0, 0, 0)';
    textIn(eyebrow, 'translate3d(' + (sign * -12) + 'px, 0, 0)', rest, [540, 360, 'cubic-bezier(0.22, 1, 0.36, 1)']);
    textIn(wordmark, 'translate3d(' + (sign * -14) + 'px, 2px, 0) scale(0.96)', rest + ' scale(1)', [610, 420, 'cubic-bezier(0.22, 1.12, 0.36, 1)']);
    textIn(urlLine, 'translate3d(' + (sign * -10) + 'px, 0, 0)', rest, [700, 380, 'cubic-bezier(0.22, 1, 0.36, 1)']);
  }

  function startIdle(mirrored, showMs) {
    const cycles = Math.max(1, Math.round(showMs / 4000));
    const loop = { duration: showMs / cycles, iterations: cycles };

    trackAnim(badgeFloat.animate(
      [
        { offset: 0, transform: 'translate3d(0px, 0px, 0)', easing: 'ease-in-out' },
        { offset: 0.45, transform: 'translate3d(0px, -3.5px, 0)', easing: 'ease-in-out' },
        { offset: 0.78, transform: 'translate3d(0px, 1.2px, 0)', easing: 'ease-in-out' },
        { offset: 1, transform: 'translate3d(0px, 0px, 0)' }
      ],
      loop
    ));

    trackAnim(medallionBob.animate(
      [
        { offset: 0, transform: 'rotate(0deg) scale(1)', easing: 'ease-in-out' },
        { offset: 0.35, transform: 'rotate(' + (mirrored ? 2.2 : -2.2) + 'deg) scale(1.015)', easing: 'ease-in-out' },
        { offset: 0.72, transform: 'rotate(' + (mirrored ? -1.8 : 1.8) + 'deg) scale(0.992)', easing: 'ease-in-out' },
        { offset: 1, transform: 'rotate(0deg) scale(1)' }
      ],
      loop
    ));

    trackAnim(halo.animate(
      [
        { offset: 0, transform: 'scale(1)', opacity: 0.82, easing: 'ease-in-out' },
        { offset: 0.5, transform: 'scale(1.08)', opacity: 0.96, easing: 'ease-in-out' },
        { offset: 1, transform: 'scale(1)', opacity: 0.82 }
      ],
      loop
    ));

    trackAnim(plateSheen.animate(
      [
        { offset: 0, transform: 'translate3d(-110px, 0, 0) skewX(-22deg)', opacity: 0 },
        { offset: 0.34, transform: 'translate3d(-110px, 0, 0) skewX(-22deg)', opacity: 0, easing: 'ease-out' },
        { offset: 0.45, transform: 'translate3d(60px, 0, 0) skewX(-22deg)', opacity: 0.72, easing: 'ease-in' },
        { offset: 0.62, transform: 'translate3d(440px, 0, 0) skewX(-22deg)', opacity: 0 },
        { offset: 1, transform: 'translate3d(440px, 0, 0) skewX(-22deg)', opacity: 0 }
      ],
      loop
    ));
  }

  function flipCoin(sign) {
    trackAnim(coin.animate(coinFrames(sign), { duration: FLIP_MS, fill: 'forwards' }));
    trackAnim(coinGlint.animate(
      [
        { offset: 0, transform: 'translate3d(-70px, 0, 0) rotate(18deg)', opacity: 0 },
        { offset: 0.45, transform: 'translate3d(30px, 0, 0) rotate(18deg)', opacity: 0.55 },
        { offset: 1, transform: 'translate3d(150px, 0, 0) rotate(18deg)', opacity: 0 }
      ],
      { delay: GLINT_DELAY_MS, duration: GLINT_MS, easing: 'ease-in-out', fill: 'both' }
    ));
  }

  function leave(p) {
    const textOut = [
      { transform: 'translate3d(0, 0, 0)', opacity: 1 },
      { transform: 'translate3d(' + (p.sign * -8) + 'px, 0, 0)', opacity: 0 }
    ];
    trackAnim(eyebrow.animate(textOut, { duration: 180, easing: 'ease-in', fill: 'forwards' }));
    trackAnim(wordmark.animate(textOut, { duration: 190, easing: 'ease-in', fill: 'forwards' }));
    trackAnim(urlLine.animate(textOut, { duration: 160, easing: 'ease-in', fill: 'forwards' }));

    trackAnim(plate.animate(
      [
        { offset: 0, transform: 'translate3d(0%, 0, 0) scale(1, 1)', opacity: 1, easing: 'cubic-bezier(0.4, 0, 0.6, 1)' },
        { offset: 0.22, transform: 'translate3d(' + (p.sign * 3.5) + '%, 0, 0) scale(1.02, 0.99)', opacity: 1, easing: 'cubic-bezier(0.55, 0, 0.85, 0.35)' },
        { offset: 0.86, transform: 'translate3d(' + (p.sign * -98) + '%, 0, 0) scale(0.94, 0.97)', opacity: 1 },
        { offset: 1, transform: 'translate3d(' + (p.sign * -108) + '%, 0, 0) scale(0.92, 0.96)', opacity: 0 }
      ],
      { delay: 40, duration: 300, fill: 'forwards' }
    ));

    trackAnim(medallionShell.animate(
      medallionFrames(p.axis.vertical ? VERTICAL_OUT : HORIZONTAL_OUT, p.axis),
      { delay: 240, duration: 520, fill: 'forwards' }
    ));

    trackAnim(halo.animate(
      [
        { transform: 'scale(1)', opacity: 0.82 },
        { transform: 'scale(0.45)', opacity: 0 }
      ],
      { delay: 260, duration: 420, easing: 'ease-in', fill: 'forwards' }
    ));

    trackTimer(clearRun, EXIT_MS + 40);
  }

  function runFull(p, showMs) {
    enterMedallion(p);
    enterPlate(p.sign);
    slot.style.opacity = '1';
    trackTimer(function () { startIdle(p.mirrored, showMs); }, ENTRANCE_MS);
    if (premium) {
      trackTimer(function () { flipCoin(p.sign); }, FLIP_AT_MS);
    }
    trackTimer(function () { leave(p); }, ENTRANCE_MS + showMs);
    return ENTRANCE_MS + showMs + EXIT_MS;
  }

  function play(dir) {
    clearRun();
    const p = placement(DIRS.includes(dir) ? dir : nextDir());
    const showMs = config.show * 1000;
    return page.reduced() ? runReduced(showMs) : runFull(p, showMs);
  }

  function later(fn, ms) {
    window.clearTimeout(nextTimer);
    nextTimer = window.setTimeout(fn, Math.max(0, ms));
  }

  function applyDocument(body) {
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
    config = sanitize({ show_seconds: params.get('show'), directions: (params.get('from') || '').split(','), align: params.get('align') }, config);
    premium = params.get('premium') === '1';
    if (badgeCatalog) {
      slot.style.opacity = '1';
      coin.style.transform = premium ? 'rotateY(180deg)' : '';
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

  function warmLogos() {
    Array.prototype.forEach.call(document.querySelectorAll('.logo'), function (img) {
      img.decode().catch(function () {});
    });
  }

  page.register('powered', {
    running: false,
    previewKey: '1',
    start: function (body) {
      applyDocument(body);
      if (this.running) return;
      this.running = true;
      later(liveCycle, FIRST_DELAY_MS);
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
      return badgeCatalog ? page.studioScale(slot, 461, 114) : scale;
    }
  });

  window.__powered = {
    play: function (dir) {
      play(typeof dir === 'string' ? dir.trim().toLowerCase() : undefined);
    }
  };

  warmLogos();
})(overlayPage);
