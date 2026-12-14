// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  const NOW_SWAP_MS = 360;
  const NO_ART = { el: null, paint: function () {} };
  const kit = songs.kit;
  const mk = kit.mk;

  function declared(on, node) {
    return on ? node : null;
  }

  function appendSlots(parent, nodes) {
    nodes.forEach(function (node) {
      if (node) parent.append(node);
    });
    return parent;
  }

  function nowArt(draw) {
    if (!draw) return NO_ART;
    const el = mk('div', 'n-art');
    return { el: el, paint: draw(el) };
  }

  function nowRow(n, slots) {
    const row = { el: mk('div', 'n-row'), title: mk('span', 'n-rt'), artist: mk('span', 'n-ra'), by: mk('span', 'n-rb') };
    const names = appendSlots(mk('span', 'n-names'), [row.title, declared(slots.artist, row.artist)]);
    appendSlots(row.el, [declared(slots.index, mk('span', 'n-idx', String(n))), names, declared(slots.requester, row.by)]);
    return row;
  }

  function fillRow(row, t) {
    row.title.textContent = t ? t.title : '';
    row.artist.textContent = t ? t.artist : '';
    row.by.textContent = t ? t.requester : '';
    row.el.classList.toggle('is-blank', !t);
  }

  function nowQueue(slots) {
    const rows = [];
    const list = mk('div', 'n-rows n-swap');
    for (let n = 1; n <= slots.rows; n += 1) {
      rows.push(nowRow(n, slots));
      list.append(rows[n - 1].el);
    }
    const el = mk('div', 'n-queue');
    el.append(mk('div', 'n-qhead', kit.copy.next), list);
    return {
      el: el,
      fill: function (items) {
        rows.forEach(function (row, k) { fillRow(row, items[k]); });
      }
    };
  }

  function nowCard(spec, art) {
    const card = { el: mk('div', 'n-card'), title: mk('div', 'n-title n-swap'), artist: mk('div', 'n-artist n-swap'), by: mk('div', 'n-by n-swap is-none'), elapsed: mk('span', 'n-elapsed', '0:00'), total: mk('span', 'n-total', '0:00'), fill: mk('div', 'n-fill') };
    const eyebrow = mk('div', 'n-eb');
    eyebrow.append(mk('span', 'n-eb-live', kit.copy.now), mk('span', 'n-eb-paused', kit.copy.paused));
    const hint = mk('span', 'n-hint');
    kit.hintInto(hint, 'n-cmd');
    const foot = appendSlots(mk('div', 'n-foot'), [kit.spotifyLogo(), declared(spec.hint, hint)]);
    const track = appendSlots(mk('div', 'n-track'), [card.fill]);
    const progress = appendSlots(mk('div', 'n-progress'), [declared(spec.times, card.elapsed), track, declared(spec.times, card.total)]);
    appendSlots(card.el, [art.el, declared(spec.status, eyebrow), foot, card.title, card.artist, declared(spec.requester, card.by), progress]);
    return card;
  }

  function settleNow(widget) {
    widget.classList.add('no-t');
    widget.dataset.phase = 'below';
    void widget.offsetWidth;
    widget.classList.remove('no-t');
    widget.dataset.phase = 'in';
  }

  function buildLayout(spec, root, ctx) {
    const art = nowArt(spec.art);
    const queue = nowQueue(spec.queue);
    const card = nowCard(spec, art);
    const widget = mk('div', 'n-widget is-empty');
    widget.dataset.phase = 'in';
    widget.append(queue.el, card.el);
    root.append(widget);
    const write = kit.progressWriter(card.elapsed, card.total, card.fill);
    let track = null;
    let upcoming = [];

    function applyTrack() {
      art.paint(track);
      kit.scrollText(card.title, track.title);
      kit.scrollText(card.artist, track.artist);
      card.by.textContent = track.requester ? kit.copy.by + ' ' + track.requester : '';
      card.by.classList.toggle('is-none', !track.requester);
      queue.fill(upcoming);
    }

    function swapTrack() {
      widget.dataset.phase = 'out';
      ctx.later(function () {
        applyTrack();
        settleNow(widget);
      }, NOW_SWAP_MS);
    }

    return {
      show: function (current, list, mode) {
        track = current;
        upcoming = list.slice(0, spec.queue.rows);
        if (mode === 'quiet') queue.fill(upcoming);
        else if (mode === 'init') applyTrack();
        else swapTrack();
      },
      paused: function (on) { widget.classList.toggle('is-paused', on); },
      empty: function (on) { widget.classList.toggle('is-empty', on); },
      upNext: function (on) { widget.classList.toggle('is-upnext-off', !on); },
      frame: write
    };
  }

  songs.builders.layout = function (spec) {
    return function (root, ctx) { return buildLayout(spec, root, ctx); };
  };
})(overlayPage.kind('songqueue'));
