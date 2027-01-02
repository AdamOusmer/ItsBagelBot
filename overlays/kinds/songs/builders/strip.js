// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (page, songs) {
  const STRIP_APPLY_MS = 300;
  const kit = songs.kit;
  const mk = kit.mk;

  function group(list) {
    const g = mk('div', 's-mq-group');
    list.forEach(function (t, k) {
      const item = mk('div', 's-mq-item');
      item.append(mk('span', 's-n', '0' + (k + 1)), mk('span', 's-t', t.title), mk('span', 's-a', t.artist));
      if (t.requester) {
        const chip = mk('span', 's-chip s-req');
        chip.append(mk('span', '', t.requester));
        item.append(chip);
      }
      g.append(item, mk('span', 's-mq-rule'));
    });
    return g;
  }

  function stripStatus(elapsed, total) {
    const eyebrow = mk('span', 's-chip s-chip-eb');
    eyebrow.append(mk('span', '', kit.copy.paused));
    const time = mk('div', 's-time');
    time.append(elapsed, ' / ', total);
    const status = mk('div', 's-status');
    status.append(eyebrow, time);
    return status;
  }

  function stripUpNext(reel) {
    const marquee = mk('div', 's-marquee');
    marquee.append(reel);
    const up = mk('div', 's-up');
    up.append(mk('div', 's-rule'), mk('div', 's-eyebrow', kit.copy.next), marquee);
    return up;
  }

  function stripScale(widget, wide) {
    const width = parseFloat(getComputedStyle(widget).getPropertyValue('--strip-min'));
    if (kit.studio && !wide) return page.studioScale(widget, width, widget.offsetHeight);
    return Math.min(Math.max(1, innerWidth / page.width), innerWidth / width, innerHeight / widget.offsetHeight);
  }

  function buildStrip(root, ctx, wide) {
    const widget = mk('div', 's-widget is-empty');
    const strip = mk('div', 's-strip');
    const art = mk('div', 's-art');
    const title = mk('div', 's-title');
    const artist = mk('span', 's-artist');
    const reqText = mk('span');
    const req = mk('span', 's-chip s-req is-off');
    req.append(reqText);
    const line = mk('div', 's-line');
    line.append(artist, req);
    const meta = mk('div', 's-meta');
    meta.append(title, line);
    const elapsed = mk('b');
    const total = mk('span');
    const info = mk('div', 's-info');
    info.append(mk('span', 'songs-hint', kit.hint), kit.spotifyLogo());
    const np = mk('div', 's-np');
    np.append(art, meta, stripStatus(elapsed, total), mk('div', 's-rule'), info);
    const reel = mk('div', 's-mq');
    const row = mk('div', 's-row');
    row.append(np, stripUpNext(reel));
    const fill = mk('span', 's-fill');
    const progress = mk('div', 's-progress');
    progress.append(fill);
    const wipe = mk('div', 's-wipe');
    strip.append(row, progress, wipe);
    widget.append(strip);
    root.append(widget);
    const write = kit.progressWriter(elapsed, total, fill);

    function applyTrack(t) {
      kit.paintArt(art, t);
      kit.scrollText(title, t.title);
      kit.scrollText(artist, t.artist);
      reqText.textContent = t.requester;
      req.classList.toggle('is-off', !t.requester);
    }

    function applyQueue(list) {
      reel.textContent = '';
      reel.append(group(list), group(list));
    }

    function swap(current, next) {
      wipe.classList.remove('go');
      void wipe.offsetWidth;
      wipe.classList.add('go');
      ctx.later(function () {
        applyTrack(current);
        applyQueue(next);
      }, STRIP_APPLY_MS);
    }

    return {
      show: function (current, list, mode) {
        const next = list.slice(0, kit.queueRows);
        if (mode === 'swap') return swap(current, next);
        if (mode === 'init') applyTrack(current);
        applyQueue(next);
      },
      paused: function (on) { widget.classList.toggle('is-paused', on); },
      empty: function (on) { widget.classList.toggle('is-empty', on); },
      upNext: function (on) { widget.classList.toggle('is-upnext-off', !on); },
      frame: function (elapsedSec, durationSec) { write(elapsedSec, durationSec); },
      scale: function () { return stripScale(widget, wide); }
    };
  }

  songs.builders.strip = function (wide) {
    return function (root, ctx) { return buildStrip(root, ctx, wide); };
  };
})(overlayPage, overlayPage.kind('songqueue'));
