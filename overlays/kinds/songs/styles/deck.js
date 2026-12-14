// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  const DECK_RECYCLE_MS = 640;
  const DECK_TOGGLE_MS = 360;
  const kit = songs.kit;
  const mk = kit.mk;

  function cardFull(c) {
    const ebs = mk('div', 'k-ebs');
    ebs.append(mk('span', 'k-eb k-eb-paused', kit.copy.paused));
    const chip = mk('div', 'k-chip');
    chip.append(mk('span', 'k-pre', 'by'), c.name);
    const top = mk('div', 'k-top');
    top.append(ebs, chip);
    const heads = mk('div', 'k-heads');
    heads.append(c.title, c.artist);
    const meta = mk('div', 'k-meta');
    meta.append(top, heads);
    const main = mk('div', 'k-main');
    main.append(c.art, meta);
    const track = mk('div', 'k-track');
    track.append(c.fill);
    const time = mk('div', 'k-time');
    time.append(c.elapsed, mk('span', 'k-sep', '/'), c.total);
    const progress = mk('div', 'k-progress');
    progress.append(track, time);
    const full = mk('div', 'k-full');
    full.append(main, progress);
    return full;
  }

  function cardPeek(c) {
    const rank = mk('div', 'k-rank');
    rank.append(mk('span', 'k-tag k-tag-1', kit.copy.next), mk('span', 'k-tag k-tag-2', '02'), mk('span', 'k-tag k-tag-3', '03'));
    const preq = mk('span', 'k-preq');
    preq.append(c.pname);
    const peek = mk('div', 'k-peek');
    peek.append(rank, c.ptitle, preq);
    return peek;
  }

  function makeCard() {
    const c = {
      id: null,
      el: mk('div', 'k-card'),
      art: mk('div', 'k-art'),
      title: mk('div', 'k-title'),
      artist: mk('div', 'k-artist'),
      name: mk('span', 'k-name'),
      ptitle: mk('span', 'k-ptitle'),
      pname: mk('span', 'k-pname'),
      elapsed: mk('span', 'k-el'),
      total: mk('span'),
      fill: mk('div', 'k-fill')
    };
    c.el.dataset.slot = '4';
    c.el.dataset.hasRequester = 'true';
    c.el.append(mk('div', 'k-sheen k-sheen-live'), mk('div', 'k-sheen k-sheen-paused'), cardFull(c), cardPeek(c), mk('div', 'k-shade'));
    c.write = kit.progressWriter(c.elapsed, c.total, c.fill);
    return c;
  }

  function populate(c, t) {
    const by = t ? t.requester : '';
    c.id = t ? t.id : null;
    c.el.classList.toggle('is-blank', !t);
    kit.paintArt(c.art, t);
    kit.scrollText(c.title, t ? t.title : '');
    kit.scrollText(c.artist, t ? t.artist : '');
    kit.scrollText(c.ptitle, t ? t.title : '');
    c.el.dataset.hasRequester = by ? 'true' : 'false';
    c.name.textContent = by;
    c.pname.textContent = by;
    c.write(0, t ? t.durationSec : 0);
  }

  function snap(c, slot, t) {
    c.el.classList.add('no-transition');
    c.el.dataset.slot = String(slot);
    populate(c, t);
    void c.el.offsetWidth;
    c.el.classList.remove('no-transition');
  }

  function toggleUpNext(widget, ctx, on) {
    widget.classList.add('is-toggling-upnext');
    ctx.later(function () { widget.classList.remove('is-toggling-upnext'); }, DECK_TOGGLE_MS);
    widget.classList.toggle('is-upnext-off', !on);
  }

  function snapUpNext(widget, on) {
    widget.classList.add('no-transition');
    widget.classList.toggle('is-upnext-off', !on);
    void widget.offsetWidth;
    widget.classList.remove('no-transition');
  }

  function isReset(pool, current, mode) {
    return mode === 'init' || (mode === 'swap' && pool[1].id !== current.id);
  }

  function buildDeck(root, ctx) {
    const widget = mk('div', 'k-widget is-empty');
    const stage = mk('div', 'k-stage');
    const foot = mk('div', 'k-foot');
    const hint = mk('span');
    kit.hintInto(hint, 'k-cmd');
    foot.append(kit.spotifyLogo(), hint);
    widget.append(stage, foot);
    root.append(widget);

    const pool = [0, 1, 2, 3, 4].map(function () {
      const c = makeCard();
      stage.append(c.el);
      return c;
    });
    let want = [];
    let recycle = null;

    function finishRecycle() {
      if (!recycle) return;
      const job = recycle;
      recycle = null;
      snap(job, 4, want[4]);
    }

    function advance() {
      finishRecycle();
      const exiting = pool.shift();
      exiting.el.dataset.slot = 'exit';
      pool.forEach(function (c, i) { c.el.dataset.slot = String(i); });
      pool.push(exiting);
      recycle = exiting;
      ctx.later(function () { if (recycle === exiting) finishRecycle(); }, DECK_RECYCLE_MS);
    }

    function sync() {
      pool.forEach(function (c, i) {
        const t = want[i];
        if (c !== recycle && c.id !== (t ? t.id : null)) populate(c, t);
      });
    }

    function reset() {
      finishRecycle();
      pool.forEach(function (c, i) { snap(c, i, want[i]); });
    }

    return {
      snap: true,
      show: function (current, list, mode) {
        want = [current].concat(list.slice(0, 4));
        if (isReset(pool, current, mode)) return reset();
        if (mode === 'swap') advance();
        sync();
      },
      paused: function (on) { widget.classList.toggle('is-paused', on); },
      empty: function (on) { widget.classList.toggle('is-empty', on); },
      upNext: function (on, immediate) {
        if (immediate) snapUpNext(widget, on);
        else toggleUpNext(widget, ctx, on);
      },
      frame: function (elapsedSec, durationSec) { pool[0].write(elapsedSec, durationSec); }
    };
  }

  songs.registerStyle('deck', { build: buildDeck });
})(overlayPage.kind('songqueue'));
