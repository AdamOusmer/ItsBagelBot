// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

'use strict';

const found = { res: null };

function petLine(res) {
  if (res.status === 200) return t('configPetFound', { name: res.body.name });
  return t(res.status === 404 ? 'configPetNone' : 'configUnknown');
}

function overlayLine(res) {
  if (res.status === 200) return t(res.body.awake ? 'configOpen' : 'configClosed');
  return t(res.status === 404 ? 'configClosed' : 'configUnknown');
}

function paintSetup() {
  paintCopy();
  setText(byId('foundPet'), found.res ? petLine(found.res) : t('loading'));
  setText(byId('foundOverlay'), found.res ? overlayLine(found.res) : t('loading'));
}

async function check() {
  found.res = await request('');
  state.loadedAt = Date.now();
  paintSetup();
}

function startSetup() {
  const copy = loadCopy().then(paintSetup);
  let authorized = false;
  Twitch.ext.onContext((context) => {
    onContext(context);
    paintSetup();
  });
  Twitch.ext.onVisibilityChanged((visible) => {
    if (visible && Date.now() - state.loadedAt > POLL_MS) check();
  });
  Twitch.ext.onAuthorized((auth) => {
    useToken(auth.token);
    if (authorized) return;
    authorized = true;
    copy.then(check);
  });
}

startSetup();
