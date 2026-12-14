// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

var overlayPage = (function () {
  const CANVAS_WIDTH = 1920;
  const CANVAS_HEIGHT = 1080;
  const GONE_RETRY_MS = 5 * 60 * 1000;
  const RETRY_MIN_MS = 5000;
  const RETRY_SPREAD_MS = 10000;
  const NOTICES = {
    alpha_required: 'This overlay needs an alpha account.',
    not_found: 'This overlay link is no longer valid.'
  };
  const canvas = document.querySelector('.canvas');
  const params = new URLSearchParams(window.location.search);
  const notice = document.getElementById('notice');
  const runtimeUrl = metaContent('overlay-runtime');
  const sandboxOrigin = metaContent('overlay-sandbox');
  const kinds = new Map();
  let linkHeaders = null;
  let runtimeLoad = null;
  let retryFloorMs = 0;
  let activeTemplate = null;
  let syncTimer = 0;
  let overlay = null;
  let previewShown = true;
  let heldAnimations = [];

  function metaContent(name) {
    return document.querySelector('meta[name="' + name + '"]').content;
  }

  function prefersReduced() {
    return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  }

  function studioScale(widget, width, height) {
    const inset = Math.min(80, Math.min(innerWidth, innerHeight) * 0.16);
    const scale = Math.min(1.5, (innerWidth - inset) / width, (innerHeight - inset) / height) || 1;
    const pixel = devicePixelRatio || 1;
    const center = (size, content) => Math.round((size - content * scale) * pixel / 2) / pixel / scale + 'px';
    widget.style.left = center(innerWidth, width);
    widget.style.bottom = center(innerHeight, height);
    return scale;
  }

  function kindScale() {
    let scale = Math.min(innerWidth / CANVAS_WIDTH, innerHeight / CANVAS_HEIGHT);
    kinds.forEach(function (kind) {
      if (kind.scale) scale = kind.scale(scale);
    });
    return scale || 1;
  }

  function snapping(scale) {
    if (Number(canvas.style.zoom) === scale) return [];
    const nodes = [];
    kinds.forEach(function (kind) {
      const node = kind.snap ? kind.snap() : null;
      if (node) nodes.push(node);
    });
    return nodes;
  }

  function fitCanvas() {
    const scale = kindScale();
    const snaps = snapping(scale);
    snaps.forEach(function (node) { node.classList.add('no-transition'); });
    canvas.style.width = innerWidth / scale + 'px';
    canvas.style.height = innerHeight / scale + 'px';
    canvas.style.zoom = scale;
    snaps.forEach(function (node) {
      void node.offsetWidth;
      node.classList.remove('no-transition');
    });
  }

  function register(name, kind) {
    kinds.set(name, kind);
    return kind;
  }

  function kindOf(name) {
    return kinds.get(name);
  }

  function previewKind() {
    const key = params.get('preview');
    let found = null;
    kinds.forEach(function (kind) {
      if (kind.previewKey === key) found = kind;
    });
    return found;
  }

  function fromParent(event, type) {
    return event.source === window.parent && !!event.data && event.data.type === type;
  }

  function serverNow() {
    return overlay ? overlay.serverNow() : Date.now();
  }

  function reportShown() {
    if (overlay) overlay.shown();
  }

  function loadRuntime() {
    if (!runtimeLoad) {
      runtimeLoad = new Promise(function (resolve, reject) {
        const tag = document.createElement('script');
        tag.src = runtimeUrl;
        tag.onload = function () { resolve(window.__overlayRuntime); };
        tag.onerror = function () { reject(new Error('runtime unavailable')); };
        document.head.append(tag);
      }).catch(function (error) {
        runtimeLoad = null;
        throw error;
      });
    }
    return runtimeLoad;
  }

  function dropAlert(ctl) {
    ctl.started('dropped');
    ctl.done();
  }

  const customTemplate = {
    body: null,
    overlay: null,
    ready: null,
    start: function (body) {
      this.body = body;
      this.ready = loadRuntime().then(function (api) {
        const current = customTemplate.body;
        if (!current) return null;
        if (!customTemplate.overlay) customTemplate.overlay = api.mount(document.getElementById('custom'), sandboxOrigin);
        customTemplate.overlay.setDocument(current.document);
        return customTemplate.overlay;
      });
      this.ready.catch(retrySync);
    },
    stop: function () {
      this.body = null;
      this.ready = null;
      if (this.overlay) this.overlay.dispose();
      this.overlay = null;
    },
    feed: function (name, data) {
      if (this.ready) this.ready.then(function (overlay) { if (overlay) overlay.feed(name, data); }).catch(function () {});
    },
    alert: function (data, ctl) {
      const ready = this.ready;
      if (!ready) {
        dropAlert(ctl);
        return;
      }
      ready.then(function (overlay) {
        if (overlay) overlay.feed('event', JSON.stringify(data));
        ctl.started(overlay ? undefined : 'dropped');
        ctl.done();
      }).catch(function () {
        dropAlert(ctl);
      });
    }
  };

  function showNotice(key) {
    notice.textContent = key ? NOTICES[key] || NOTICES.not_found : '';
    notice.style.opacity = key ? '1' : '0';
  }

  function haltTemplate() {
    if (activeTemplate) activeTemplate.stop();
    activeTemplate = null;
  }

  function scheduleSync(ms) {
    window.clearTimeout(syncTimer);
    syncTimer = window.setTimeout(sync, ms);
  }

  function retryAfterMs(res) {
    const raw = res.headers.get('retry-after');
    const seconds = Number(raw);
    const delay = Number.isFinite(seconds) ? seconds * 1000 : Date.parse(raw) - Date.now();
    return Math.max(0, delay || 0);
  }

  function retrySync() {
    const floor = retryFloorMs;
    retryFloorMs = 0;
    scheduleSync(Math.max(floor, RETRY_MIN_MS + Math.random() * RETRY_SPREAD_MS));
  }

  function closeEvents() {
    if (overlay) overlay.stop();
    overlay = null;
  }

  function handles(method) {
    return !!activeTemplate && !!activeTemplate[method];
  }

  function playAlert(alert, ctl) {
    const runMs = handles('playNow') ? activeTemplate.playNow(alert.data) : undefined;
    if (runMs === undefined) {
      dropAlert(ctl);
      return;
    }
    ctl.started();
    window.setTimeout(ctl.done, runMs);
  }

  function deliverAlert(alert, ctl) {
    if (handles('alert')) {
      activeTemplate.alert(alert.data, ctl);
      return;
    }
    playAlert(alert, ctl);
  }

  function openEvents() {
    if (overlay) return;
    overlay = createOverlayClient({
      EventSource: createOverlayClient.HeaderEventSource,
      headers: linkHeaders,
      fetch: function (url, init) { return fetch(url, init); },
      storage: window.localStorage,
      now: function () { return Date.now(); },
      setTimeout: function (fn, ms) { return window.setTimeout(fn, ms); },
      clearTimeout: function (id) { window.clearTimeout(id); },
      random: function () { return Math.random(); },
      basePath: '/o',
      pageVersion: metaContent('overlay-version'),
      reload: function () { window.location.reload(); },
      token: '',
      onFeed: function (name, data) {
        if (handles('feed')) activeTemplate.feed(name, data);
      },
      onAlert: deliverAlert,
      onRevision: function () { sync(); },
      onStop: function () {
        overlay = null;
        deny('not_found');
      }
    });
    overlay.start();
  }

  async function fetchDocument() {
    try {
      const res = await fetch('/o/doc', { headers: linkHeaders, credentials: 'omit', redirect: 'error', cache: 'no-store' });
      if (res.ok) return { state: 'ok', body: await res.json() };
      if (res.status === 403) return { state: 'denied', reason: (await res.json()).reason };
      if (res.status === 401) return { state: 'denied', reason: 'not_found' };
      if (res.status === 429) retryFloorMs = retryAfterMs(res);
    } catch (_) {}
    return { state: 'retry' };
  }

  function deny(reason) {
    haltTemplate();
    closeEvents();
    showNotice(reason);
    scheduleSync(GONE_RETRY_MS);
  }

  function render(body) {
    const doc = body.document;
    const template = doc.kind === 'custom' ? customTemplate : kinds.get(doc.template);
    if (template) {
      showNotice('');
      if (activeTemplate && activeTemplate !== template) activeTemplate.stop();
      activeTemplate = template;
      template.start(body);
    } else {
      haltTemplate();
      showNotice('not_found');
    }
    openEvents();
  }

  async function sync() {
    const result = await fetchDocument();
    if (result.state === 'ok') render(result.body);
    else if (result.state === 'denied') deny(result.reason);
    else retrySync();
  }

  function holdAnimations() {
    heldAnimations = document.getAnimations().filter(function (anim) { return anim.playState === 'running'; });
    heldAnimations.forEach(function (anim) { anim.pause(); });
  }

  function releaseAnimations() {
    heldAnimations.forEach(function (anim) {
      if (anim.playState === 'paused') anim.play();
    });
    heldAnimations = [];
  }

  function showPreview(shown) {
    previewShown = shown;
    if (!shown) holdAnimations();
    activeTemplate.visible(shown);
    if (shown) releaseAnimations();
  }

  function onPreviewMessage(event) {
    if (!fromParent(event, 'preview-visibility')) return;
    const shown = event.data.visible === true;
    if (shown !== previewShown) showPreview(shown);
  }

  function boot() {
    const preview = previewKind();
    linkHeaders = { Authorization: 'Bearer ' + (preview ? '' : window.location.hash.slice(1)) };
    fitCanvas();
    addEventListener('resize', fitCanvas);
    if (!preview) return sync();
    activeTemplate = preview;
    window.addEventListener('message', onPreviewMessage);
    preview.preview();
  }

  return {
    params: params,
    width: CANVAS_WIDTH,
    register: register,
    kind: kindOf,
    fit: fitCanvas,
    studioScale: studioScale,
    reduced: prefersReduced,
    now: serverNow,
    shown: reportShown,
    fromParent: fromParent,
    boot: boot
  };
})();
