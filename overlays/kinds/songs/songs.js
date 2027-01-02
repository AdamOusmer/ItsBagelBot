// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (page) {
  const SONGS_HINT = 'Song requests: !sr';
  const SONGS_COPY = { paused: 'Paused', next: 'Up next', now: 'Now playing', by: 'Requested by' };
  const SONGS_COVERS = [
    { colors: ['#24584a', '#d8bf91', '#f3e6cb', '#111113'], paint: 'radial-gradient(circle at 50% 64%, #f3e6cb 0, #f3e6cb 13%, rgba(243,230,203,0) 14%), linear-gradient(180deg, #24584a 0%, #d8bf91 63%, #111113 63.5%, #1a1a1d 100%)' },
    { colors: ['#2f735f', '#eadbbd', '#62a593', '#111113'], paint: 'repeating-radial-gradient(circle at 30% 70%, rgba(234,219,189,.55) 0, rgba(234,219,189,.55) 2px, rgba(234,219,189,0) 2px, rgba(234,219,189,0) 9px), linear-gradient(150deg, #2f735f, #111113)' },
    { colors: ['#1f2926', '#d8bf91', '#62a593', '#111113'], paint: 'radial-gradient(circle at 26% 30%, rgba(216,191,145,.95) 0, rgba(216,191,145,0) 52%), radial-gradient(circle at 78% 74%, rgba(98,165,147,.9) 0, rgba(98,165,147,0) 56%), linear-gradient(160deg, #1f2926, #111113)' },
    { colors: ['#2f735f', '#d8bf91', '#111113', '#1a1a1d'], paint: 'linear-gradient(115deg, #111113 0 28%, #2f735f 28% 50%, #d8bf91 50% 64%, #1a1a1d 64% 100%)' },
    { colors: ['#3d6b5c', '#eadbbd', '#15201b', '#62a593'], paint: 'radial-gradient(ellipse 42% 58% at 50% 100%, #eadbbd 0, #eadbbd 96%, rgba(234,219,189,0) 100%), linear-gradient(180deg, #3d6b5c, #15201b)' },
    { colors: ['#24584a', '#d8bf91', '#62a593', '#8f7a58'], paint: 'radial-gradient(circle at 60% 40%, rgba(17,17,19,.55) 0, rgba(17,17,19,0) 40%), conic-gradient(from 200deg at 60% 40%, #24584a, #d8bf91, #62a593, #8f7a58, #24584a)' }
  ];
  const SONGS_QUEUE_ROWS = 3;
  const SONGS_SCROLL_PX_SEC = 28;
  const SONGS_SCROLL_MOVE_SHARE = 0.7;
  const SONG_COLOR = /^#[a-f0-9]{6}$/i;
  const DEMO_TRACKS = [
    { id: 'demo-1', title: 'Mr. Brightside', artists: ['The Killers'], duration_ms: 222000, requester: 'crumbcatcher', start: 58000 },
    { id: 'demo-2', title: 'Take On Me', artists: ['a-ha'], duration_ms: 225000, requester: 'lox_and_load', start: 121000 },
    { id: 'demo-3', title: 'Dreams', artists: ['Fleetwood Mac'], duration_ms: 254000, requester: 'pixelpretzel', start: 33000 },
    { id: 'demo-4', title: 'Electric Feel', artists: ['MGMT'], duration_ms: 229000, requester: 'nightowl_nox', start: 77000 },
    { id: 'demo-5', title: 'Midnight City', artists: ['M83'], duration_ms: 243000, requester: 'cream_cheese_kid', start: 24000 }
  ];
  const DEMO_TRACK_MS = 12000;
  const DEMO_PAUSE_AT = 2;
  const DEMO_PAUSE_DELAY_MS = 4000;
  const DEMO_PAUSE_MS = 3000;
  const DEMO_EMPTY_MS = 2600;

  const params = page.params;
  const studio = params.get('preview') === 'songqueue' && params.get('studio') === '1';
  const catalog = studio && params.get('catalog') === '1';
  const songsRoot = document.getElementById('songs');
  const styles = new Map();
  const demo = { timers: new Set(), index: 0, ready: false, hidden: false };

  function mk(tag, cls, text) {
    const node = document.createElement(tag);
    if (cls) node.className = cls;
    if (text !== undefined) node.textContent = text;
    return node;
  }

  function clock(totalSeconds) {
    const whole = Math.max(0, Math.floor(totalSeconds));
    const secs = whole % 60;
    return Math.floor(whole / 60) + ':' + (secs < 10 ? '0' : '') + secs;
  }

  function coverFor(track) {
    const seed = track.id + track.title;
    let hash = 0;
    for (let i = 0; i < seed.length; i += 1) hash = (hash * 31 + seed.charCodeAt(i)) >>> 0;
    return SONGS_COVERS[hash % SONGS_COVERS.length];
  }

  function coverUrl(track) {
    return /^https:\/\//.test(track.image);
  }

  function paintArt(node, track) {
    node.textContent = '';
    node.style.background = track ? coverFor(track).paint : '';
    if (!track || !coverUrl(track)) return;
    const img = mk('img', 'songs-img');
    img.alt = '';
    img.crossOrigin = 'anonymous';
    img.addEventListener('error', function () { img.remove(); });
    img.src = track.image;
    node.append(img);
  }

  const scrollWatch = typeof ResizeObserver === 'function' ? new ResizeObserver(function (entries) {
    entries.forEach(function (entry) { fitScroll(entry.target); });
  }) : null;
  const scrollSeen = new WeakSet();

  function fitScroll(box) {
    const inner = box.firstElementChild;
    const hidden = inner ? inner.offsetWidth - box.clientWidth : 0;
    box.classList.toggle('is-scroll', hidden > 1);
    if (hidden <= 1) return;
    box.style.setProperty('--mq-d', -hidden + 'px');
    box.style.setProperty('--mq-dur', (hidden / SONGS_SCROLL_PX_SEC / SONGS_SCROLL_MOVE_SHARE).toFixed(2) + 's');
  }

  function watchScroll(box) {
    if (!scrollWatch || scrollSeen.has(box)) return;
    scrollSeen.add(box);
    scrollWatch.observe(box);
  }

  function scrollText(box, text) {
    if (!box.firstElementChild) box.append(mk('span', 'mq'));
    if (box.firstElementChild.textContent === text && scrollSeen.has(box)) return;
    box.firstElementChild.textContent = text;
    box.classList.remove('is-scroll');
    watchScroll(box);
    requestAnimationFrame(function () { fitScroll(box); });
  }

  function spotifyLogo() {
    const img = mk('img', 'sp-logo');
    img.src = '/powered/assets/spotify-logo-white.svg';
    img.alt = 'Spotify';
    img.setAttribute('width', '72');
    img.setAttribute('height', '19.69');
    return img;
  }

  function hintInto(parent, cmdClass) {
    parent.classList.add('songs-hint');
    const cut = SONGS_HINT.lastIndexOf(' ') + 1;
    parent.append(SONGS_HINT.slice(0, cut), mk('span', cmdClass, SONGS_HINT.slice(cut)));
  }

  function progressWriter(elapsedNode, totalNode, fillNode) {
    let shownSec = -1;
    let shownTotal = -1;
    return function (elapsed, duration) {
      fillNode.style.transform = 'scaleX(' + (duration > 0 ? Math.min(1, elapsed / duration) : 0).toFixed(7) + ')';
      const sec = Math.floor(elapsed);
      if (sec !== shownSec) {
        shownSec = sec;
        elapsedNode.textContent = clock(sec);
      }
      if (duration !== shownTotal) {
        shownTotal = duration;
        totalNode.textContent = clock(duration);
      }
    };
  }

  function textOf(value) {
    return typeof value === 'string' ? value : '';
  }

  function artistsOf(raw) {
    return Array.isArray(raw.artists) ? raw.artists.map(String).join(', ') : '';
  }

  function songTrack(raw) {
    if (!raw || typeof raw !== 'object') return null;
    return {
      id: String(raw.id || raw.title || ''),
      title: String(raw.title || ''),
      artist: artistsOf(raw),
      image: textOf(raw.image),
      durationSec: Math.max(0, Number(raw.duration_ms) || 0) / 1000,
      requester: textOf(raw.requester)
    };
  }

  function registerStyle(id, entry) {
    styles.set(id, entry);
  }

  function styleBackground(entry) {
    return entry && entry.background ? entry.background : null;
  }

  function previewBackground(encoded) {
    if (!encoded) return null;
    try { return JSON.parse(encoded); } catch (_) { return null; }
  }

  function progressColor(raw) {
    return typeof raw === 'string' && SONG_COLOR.test(raw) ? raw : '';
  }

  function songsConfig(raw) {
    const cfg = raw && typeof raw === 'object' ? raw : {};
    const entry = styles.get(cfg.style);
    const background = cfg.background ?? styleBackground(entry);
    return { progress: progressColor(cfg.progress_color), style: entry ? cfg.style : 'glass', upNext: cfg.up_next !== false, background: songs.background.parse(background) };
  }

  function songsFrame(raw) {
    const frame = typeof raw === 'string' ? JSON.parse(raw) : raw;
    return {
      requestsEnabled: frame.requests_enabled !== false,
      current: songTrack(frame.current),
      queue: (Array.isArray(frame.up_next) ? frame.up_next : []).map(songTrack).filter(Boolean).slice(0, SONGS_QUEUE_ROWS + 2),
      progressMs: Number(frame.progress_ms) || 0,
      at: typeof frame.at === 'number' ? frame.at : page.now(),
      playing: frame.playing === true
    };
  }

  function currentWidget() {
    return songsRoot.querySelector(':scope > div');
  }

  function fitSong(widget, sceneScale) {
    const hidden = widget.classList.contains('is-upnext-off');
    const width = hidden ? widget.offsetWidth : widget.scrollWidth;
    const card = hidden && widget.querySelector('.g-card');
    const playerHeight = card && parseFloat(getComputedStyle(card).getPropertyValue('--player-height'));
    const height = card ? playerHeight || card.offsetHeight : widget.offsetHeight;
    if (studio) return page.studioScale(widget, width, height);
    const scale = Math.min(Math.max(1, sceneScale), innerWidth / width, innerHeight / height) || 1;
    widget.style.left = Math.min(48, Math.round((innerWidth / scale - width) / 2)) + 'px';
    widget.style.bottom = Math.min(48, Math.round((innerHeight / scale - height) / 2)) + 'px';
    return scale;
  }

  function songScale(widget, sceneScale) {
    const view = template.view;
    if (view && view.scale) return view.scale();
    return fitSong(widget, sceneScale);
  }

  function currentTrack() {
    return template.frame ? template.frame.current : null;
  }

  function stillShowing(track) {
    const now = currentTrack();
    return !!now && now.id === track.id;
  }

  function sampleThenRecolor(bg, track) {
    bg.sample(track).then(function () {
      if (stillShowing(track)) template.recolor();
    });
  }

  function awaitingCover(track, known) {
    return !!track && known === undefined && coverUrl(track);
  }

  function repaintCover(bg) {
    const track = currentTrack();
    const known = track ? bg.known(track) : null;
    const waiting = awaitingCover(track, known);
    if (waiting && !bg.loading(track)) sampleThenRecolor(bg, track);
    template.palette = known || (waiting && template.palette) || bg.fallback(track);
    template.repaint(bg.fromCover(template.cfg.background, template.palette));
  }

  function liveFrame() {
    return currentTrack() && template.view ? template.frame : null;
  }

  function tickIdle() {
    return !catalog && !demo.hidden && !template.raf;
  }

  function showMode(changed, shownId) {
    if (!changed) return 'quiet';
    return shownId === null ? 'init' : 'swap';
  }

  const template = {
    previewKey: 'songqueue',
    view: null,
    cfg: null,
    palette: null,
    upNext: true,
    style: '',
    frame: null,
    shownId: null,
    queueKey: '',
    raf: 0,
    testTimer: 0,
    timers: new Set(),
    ctx: {
      later: function (fn, ms) {
        const id = window.setTimeout(function () {
          template.timers.delete(id);
          fn();
        }, ms);
        template.timers.add(id);
        return id;
      },
      cancel: function (id) {
        window.clearTimeout(id);
        template.timers.delete(id);
      },
      reduced: page.reduced
    },
    start: function (body) {
      const cfg = songsConfig(body.document.songs);
      songsRoot.classList.add('is-on');
      if (cfg.style !== this.style) this.mount(cfg);
      else this.configure(cfg, false);
      if (tickIdle()) this.raf = window.requestAnimationFrame(template.tick);
    },
    repaint: function (bg) {
      songs.background.paint(bg);
      if (this.view.background) this.view.background(bg);
    },
    leaveCover: function (bg) {
      this.palette = null;
      this.repaint(bg);
    },
    recolor: function () {
      const spec = this.cfg.background;
      if (spec && spec.cover) repaintCover(songs.background);
    },
    configure: function (cfg, immediate) {
      this.cfg = cfg;
      const cover = !!cfg.background && !!cfg.background.cover;
      if (cover) this.recolor();
      else this.leaveCover(cfg.background);
      const progress = cfg.progress || (cover ? 'var(--cover-accent)' : '');
      songsRoot.classList.toggle('has-progress-color', !!progress);
      songsRoot.style.setProperty('--progress-color', progress);
      if (!immediate && this.upNext === cfg.upNext) return;
      this.upNext = cfg.upNext;
      this.view.upNext(cfg.upNext, immediate);
      page.fit();
    },
    mount: function (cfg) {
      const switching = !!this.view;
      songsRoot.classList.add('is-mounting');
      this.clearTimers();
      songsRoot.textContent = '';
      songsRoot.dataset.style = cfg.style;
      this.view = styles.get(cfg.style).build(songsRoot, this.ctx);
      this.style = cfg.style;
      this.shownId = null;
      this.queueKey = '';
      this.configure(cfg, true);
      if (this.frame) this.apply();
      void songsRoot.offsetWidth;
      songsRoot.classList.remove('is-mounting');
      if (switching && !page.reduced()) {
        songsRoot.firstElementChild.animate([{ opacity: 0.55 }, {}], { duration: 135, easing: 'ease-out' });
      }
    },
    clearTimers: function () {
      this.timers.forEach(function (id) { window.clearTimeout(id); });
      this.timers.clear();
    },
    stop: function () {
      this.cancelTest();
      window.cancelAnimationFrame(this.raf);
      this.raf = 0;
      this.clearTimers();
      songsRoot.textContent = '';
      songsRoot.classList.remove('is-on');
      page.fit();
      this.view = null;
      this.cfg = null;
      this.palette = null;
      this.style = '';
      this.frame = null;
      this.shownId = null;
      this.queueKey = '';
    },
    test: function () {
      if (this.testTimer || !this.view) return;
      const previous = this.frame || songsFrame({});
      demoFeed(0, 0, true);
      this.testTimer = window.setTimeout(() => {
        this.testTimer = 0;
        this.render(previous);
      }, DEMO_TRACK_MS);
    },
    cancelTest: function () {
      if (!this.testTimer) return;
      window.clearTimeout(this.testTimer);
      this.testTimer = 0;
    },
    feed: function (name, data) {
      if (name !== 'songs' || !this.view) return;
      let frame;
      try {
        frame = songsFrame(data);
      } catch (_) {
        return;
      }
      this.cancelTest();
      this.render(frame);
    },
    render: function (frame) {
      this.frame = frame;
      songsRoot.classList.toggle('requests-off', !frame.requestsEnabled);
      this.apply();
    },
    clearShown: function () {
      this.view.empty(true);
      this.shownId = null;
      this.queueKey = '';
    },
    show: function (f, key) {
      const changed = f.current.id !== this.shownId;
      this.view.show(f.current, f.queue, showMode(changed, this.shownId));
      this.shownId = f.current.id;
      this.queueKey = key;
      if (changed) this.recolor();
    },
    apply: function () {
      const f = this.frame;
      if (!f.current) return this.clearShown();
      const key = f.queue.map(function (t) { return t.id; }).join('|');
      if (f.current.id !== this.shownId || key !== this.queueKey) this.show(f, key);
      this.view.paused(!f.playing);
      this.view.empty(false);
    },
    tick: function () {
      const self = template;
      const f = liveFrame();
      if (f) {
        const sinceMs = f.playing ? page.now() - f.at : 0;
        const elapsed = Math.min(f.current.durationSec, Math.max(0, (f.progressMs + sinceMs) / 1000));
        self.view.frame(elapsed, f.current.durationSec);
      }
      if (!catalog) self.raf = window.requestAnimationFrame(self.tick);
    },
    scale: function (sceneScale) {
      const widget = currentWidget();
      return widget ? songScale(widget, sceneScale) : sceneScale;
    },
    snap: function () {
      return template.view && template.view.snap ? currentWidget() : null;
    },
    preview: startPreview,
    visible: function (shown) {
      if (!catalog) showDemo(shown);
    }
  };

  function demoLater(fn, ms) {
    const id = window.setTimeout(function () {
      demo.timers.delete(id);
      fn();
    }, ms);
    demo.timers.add(id);
  }

  function demoFeed(index, offsetMs, playing) {
    const track = DEMO_TRACKS[index];
    const ahead = [1, 2, 3, 4].map(function (k) { return DEMO_TRACKS[(index + k) % DEMO_TRACKS.length]; });
    template.feed('songs', { current: track, up_next: ahead, progress_ms: track.start + offsetMs, playing: playing, at: Date.now() });
  }

  function demoNext(index) {
    if (index < DEMO_TRACKS.length - 1) {
      demoStep(index + 1);
      return;
    }
    template.feed('songs', { current: null, up_next: [], progress_ms: 0, playing: false, at: Date.now() });
    demoLater(function () { demoStep(0); }, DEMO_EMPTY_MS);
  }

  function demoStep(index) {
    demo.index = index;
    demoFeed(index, 0, true);
    if (index === DEMO_PAUSE_AT) {
      demoLater(function () { demoFeed(index, DEMO_PAUSE_DELAY_MS, false); }, DEMO_PAUSE_DELAY_MS);
      demoLater(function () { demoFeed(index, DEMO_PAUSE_DELAY_MS, true); }, DEMO_PAUSE_DELAY_MS + DEMO_PAUSE_MS);
    }
    demoLater(function () { demoNext(index); }, DEMO_TRACK_MS);
  }

  const controlled = studio && params.get('controls') === '1';
  let elapsed = 0;
  let started = 0;

  let advanceTimer;

  function transport({ step, playing }) {
    window.clearTimeout(advanceTimer);
    if (started) elapsed += Date.now() - started;
    started = 0;
    if (step === 1 || step === -1) {
      demo.index = (demo.index + step + DEMO_TRACKS.length) % DEMO_TRACKS.length;
      elapsed = 0;
    }
    if (playing) {
      started = Date.now();
      const track = DEMO_TRACKS[demo.index];
      advanceTimer = window.setTimeout(function () {
        transport({ step: 1, playing: true });
      }, track.duration_ms - track.start - elapsed);
    }
    demoFeed(demo.index, elapsed, playing === true);
  }

  function demoReady() {
    demo.ready = true;
    if (controlled) return;
    if (catalog) {
      demoFeed(0, 0, true);
      template.tick();
      return;
    }
    if (!demo.hidden) demoStep(0);
  }

  function showDemo(shown) {
    demo.hidden = !shown;
    demo.timers.forEach(function (id) { window.clearTimeout(id); });
    demo.timers.clear();
    window.cancelAnimationFrame(template.raf);
    template.raf = 0;
    if (!shown) return;
    template.raf = window.requestAnimationFrame(template.tick);
    if (demo.ready && !controlled) demoStep(demo.index);
  }

  function startPreview() {
    songsRoot.classList.toggle('is-studio', studio);
    songsRoot.classList.toggle('is-catalog', catalog);
    const background = previewBackground(params.get('background'));
    template.start({ document: { songs: { style: params.get('style'), progress_color: params.get('progress_color'), up_next: params.get('upnext') !== '0', background: background } } });
    window.addEventListener('message', function (event) {
      if (!page.fromParent(event, 'songs-config')) return;
      template.start({ document: { songs: event.data.songs } });
    });
    if (controlled) {
      window.addEventListener('message', function (event) {
        if (page.fromParent(event, 'songs-transport')) transport(event.data);
      });
      transport({ playing: true });
    }
    document.fonts.ready.then(demoReady);
  }

  const songs = page.register('songqueue', template);
  songs.registerStyle = registerStyle;
  songs.builders = {};
  songs.kit = {
    copy: SONGS_COPY,
    hint: SONGS_HINT,
    queueRows: SONGS_QUEUE_ROWS,
    covers: SONGS_COVERS,
    color: SONG_COLOR,
    root: songsRoot,
    studio: studio,
    mk: mk,
    coverFor: coverFor,
    paintArt: paintArt,
    scrollText: scrollText,
    spotifyLogo: spotifyLogo,
    hintInto: hintInto,
    progressWriter: progressWriter
  };
})(overlayPage);
