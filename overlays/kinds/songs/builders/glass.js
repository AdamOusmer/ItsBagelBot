// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (songs) {
  const GLASS_SETTLE_MS = 400;
  const kit = songs.kit;
  const mk = kit.mk;

  function place(node, state) {
    node.classList.add('no-t');
    node.dataset.state = state;
    void node.offsetWidth;
    node.classList.remove('no-t');
  }

  function glassRows(tray) {
    return [1, 2, 3].map(function (n) {
      const row = { el: mk('div', 'g-row'), title: mk('span', 'g-rt'), artist: mk('span', 'g-ra'), by: mk('span', 'g-rb') };
      const names = mk('span');
      names.append(row.title, row.artist);
      row.el.dataset.state = 'in';
      row.el.append(mk('span', 'g-idx', String(n)), names, row.by);
      tray.append(row.el);
      return row;
    });
  }

  function pane(state) {
    const p = { el: mk('div', 'g-np'), art: mk('div', 'g-art'), chip: mk('span', 'g-chip'), title: mk('div', 'g-title'), artist: mk('div', 'g-artist') };
    const eyebrow = mk('div', 'g-eyebrow');
    eyebrow.append(mk('span', 'g-eb-paused', kit.copy.paused));
    const head = mk('div', 'g-head');
    head.append(eyebrow, p.chip);
    const meta = mk('div', 'g-meta');
    meta.append(head, p.title, p.artist);
    p.el.dataset.state = state;
    p.el.append(p.art, meta);
    return p;
  }

  function fillPane(p, t) {
    kit.paintArt(p.art, t);
    kit.scrollText(p.title, t.title);
    kit.scrollText(p.artist, t.artist);
    p.chip.textContent = t.requester;
    p.chip.classList.toggle('is-none', !t.requester);
  }

  function fillRow(r, t) {
    kit.scrollText(r.title, t ? t.title : '');
    kit.scrollText(r.artist, t ? t.artist : '');
    r.by.textContent = t ? t.requester : '';
    r.el.classList.toggle('is-blank', !t);
  }

  function glassProgress(parts, elapsed, total, fills) {
    const bar = mk('div', 'g-track');
    if (parts.bar) parts.bar(bar);
    bar.append(fills);
    const progress = mk('div', 'g-progress');
    progress.append(elapsed, bar, total);
    return progress;
  }

  function glassPanes(panes, ctx) {
    let active = 0;

    function showTrack(t, mode) {
      if (mode === 'init') {
        fillPane(panes[active], t);
        place(panes[active].el, 'in');
        place(panes[1 - active].el, 'below');
        return;
      }
      const incoming = panes[1 - active];
      const outgoing = panes[active];
      fillPane(incoming, t);
      incoming.el.dataset.state = 'in';
      outgoing.el.dataset.state = 'out';
      active = 1 - active;
      ctx.later(function () { place(outgoing.el, 'below'); }, GLASS_SETTLE_MS);
    }

    return showTrack;
  }

  function glassQueue(rows, ctx) {
    function swapRow(r, k, item) {
      ctx.later(function () { r.el.dataset.state = 'out'; }, k * 40);
      ctx.later(function () {
        fillRow(r, item);
        place(r.el, 'below');
        r.el.dataset.state = 'in';
      }, 160 + k * 40);
    }

    return function (list, animate) {
      rows.forEach(function (r, k) {
        if (animate) swapRow(r, k, list[k]);
        else fillRow(r, list[k]);
      });
    };
  }

  function buildGlass(root, ctx, parts) {
    const widget = mk('div', 'g-widget is-empty');
    const tray = mk('div', 'g-tray');
    tray.append(mk('div', 'g-tray-head', kit.copy.next));
    const rows = glassRows(tray);
    const panes = [pane('in'), pane('below')];
    const top = mk('div', 'g-top');
    top.append(panes[0].el, panes[1].el);
    const elapsed = mk('span', 'g-elapsed', '0:00');
    const total = mk('span', 'g-total', '0:00');
    const fills = mk('div', 'g-fills');
    fills.append(mk('div', 'g-fill g-fill-green'), mk('div', 'g-fill g-fill-idle'));
    const main = mk('div', 'g-main');
    main.append(top, glassProgress(parts, elapsed, total, fills));
    const foot = mk('div', 'g-foot');
    foot.append(kit.spotifyLogo(), mk('span', 'songs-hint', kit.hint));
    const card = mk('div', 'g-card');
    const flow = parts.surface ? parts.surface(card, widget) : null;
    card.append(main, foot);
    widget.append(tray, card);
    root.append(widget);
    const write = kit.progressWriter(elapsed, total, fills);
    const showTrack = glassPanes(panes, ctx);
    const showQueue = glassQueue(rows, ctx);

    return {
      show: function (current, list, mode) {
        if (mode !== 'quiet') showTrack(current, mode);
        showQueue(list, mode === 'swap');
      },
      paused: function (on) { widget.classList.toggle('is-paused', on); },
      empty: function (on) { widget.classList.toggle('is-empty', on); },
      upNext: function (on) { widget.classList.toggle('is-upnext-off', !on); },
      background: flow && flow.configure,
      frame: function (elapsedSec, durationSec) {
        write(elapsedSec, durationSec);
        if (flow) flow();
      }
    };
  }

  songs.builders.glass = function (parts) {
    const extras = parts || {};
    return function (root, ctx) { return buildGlass(root, ctx, extras); };
  };
})(overlayPage.kind('songqueue'));
