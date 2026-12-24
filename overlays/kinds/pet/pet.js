// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (page) {
  const FILES = '/powered/assets/pets/';
  const RETRY_MS = 15000;
  const DEFAULTS = { animal: 'corgi', color: 'own', name: 'Bagel' };
  const root = document.getElementById('pet');
  const version = '?v=' + document.querySelector('meta[name="overlay-version"]').content;
  const instant = page.params.get('preview') === 'pet';
  let opening = null;

  function load(name) {
    return fetch(FILES + name + '.pet' + version);
  }

  function open() {
    opening ??= import(FILES + 'show.min.js' + version).then(function (engine) {
      return engine.openShow({ frame: root, load: load, lively: !page.reduced(), instant: instant });
    });
    return opening;
  }

  async function wear(settings) {
    root.hidden = false;
    const show = await open();
    show.play();
    return show.dress(Object.assign({}, DEFAULTS, settings, { name: settings.name?.trim() || DEFAULTS.name }));
  }

  async function act(act) {
    (await open()).act(act);
  }

  async function visible(shown) {
    const show = await open();
    if (shown) show.play();
    else show.pause();
  }

  function onMessage(event) {
    if (page.fromParent(event, 'pet-config')) wear(event.data.settings);
    if (page.fromParent(event, 'pet-act')) act(event.data.act);
  }

  page.register('pet', {
    previewKey: 'pet',
    visible: visible,
    preview: function () {
      window.addEventListener('message', onMessage);
      wear(JSON.parse(page.params.get('settings') || '{}'));
    },
    start: function (body) {
      wear(body.document.widget.settings).catch(function () {
        window.setTimeout(function () { window.location.reload(); }, RETRY_MS);
      });
    },
    feed: function (type, data) {
      if (type === 'pet') data.acts.forEach(act);
    },
    alert: function (data, ctl) {
      act(Object.assign({ started: ctl.started, done: ctl.done }, data));
    },
    test: function () {
      act({ act: 'snack', snack: 'bagel' });
    },
    stop: function () {
      root.hidden = true;
      visible(false);
    }
  });
})(overlayPage);
