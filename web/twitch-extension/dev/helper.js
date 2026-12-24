// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

'use strict';

(() => {
  const options = { ...document.currentScript.dataset };
  const overlays = new URL('../../../overlays/', document.baseURI);
  const realFetch = window.fetch.bind(window);
  const listeners = {};
  const on = (name) => (callback) => {
    listeners[name] = callback;
  };
  const emit = (name, value) => listeners[name]?.(value);

  document.documentElement.dataset.theme = options.theme;

  const crowded = ({ touch, acts, snacks }) => ({
    touch,
    acts: [...acts, ...snacks.map((snack) => ({ ...acts[0], ...snack }))],
    snacks: [...snacks, ...acts.map((act, i) => ({ ...act, bits: 2000 + i }))],
  });
  const menu = realFetch(new URL('pet-menu.json', overlays))
    .then((res) => res.json())
    .then((all) => (options.state === 'crowded' ? crowded(all) : all));

  const reply = (status, body) =>
    new Response(status === 204 ? null : JSON.stringify(body), { status });

  const picture = (name) => new URL(`assets/pets/${name}.webp`, overlays).href;

  const said = (words, language) => (words?.[language] ?? words?.en)?.replace('{name}', options.name);

  const entry = (language) => ({ id, wait, effect, label, line }) => ({
    id,
    wait,
    effect,
    label: said(label, language),
    line: said(line, language),
    picture: picture(`act-${id}`),
  });

  async function pet(url) {
    const show = entry(new URL(url).searchParams.get('language'));
    const { touch, acts, snacks } = await menu;
    return {
      name: options.name,
      awake: options.state !== 'asleep',
      clicks: options.state !== 'clicksOff',
      bits: options.state !== 'bitsOff',
      picture: picture(`${options.animal}-${options.color}`),
      touch: show(touch),
      acts: acts.map(show),
      snacks: snacks.map(show),
    };
  }

  const channel = new BroadcastChannel('stream-pet-preview');

  async function accept(init) {
    if (init.headers['Content-Type'] !== 'application/json') return reply(400, { error: 'request' });
    const { act, receipt } = JSON.parse(init.body);
    const { touch, acts } = await menu;
    channel.postMessage(receipt ? JSON.parse(receipt) : [touch, ...acts].find(({ id }) => id === act).act);
    return reply(204);
  }

  async function answer(url, init) {
    if (options.state === 'down') return reply(503, { error: 'unavailable' });
    if (options.state === 'noPet') return reply(404, { error: 'no_pet' });
    return init.method === 'POST' ? accept(init) : reply(200, await pet(url));
  }

  window.fetch = async (url, init = {}) => {
    if (!String(url).startsWith('https://overlay.itsbagelbot.com/')) return realFetch(url, init);
    await new Promise((resolve) => setTimeout(resolve, 120));
    return answer(url, init);
  };

  const products = async () => (await menu).snacks.map(({ id, bits }) => ({
    sku: id,
    displayName: id,
    cost: { amount: String(bits), type: 'bits' },
  }));

  async function useBits(sku) {
    const { bits } = (await menu).snacks.find(({ id }) => id === sku);
    const receipt = JSON.stringify({ act: 'snack', snack: sku, by: 'Moonbeam', bits });
    setTimeout(() => emit('complete', { initiator: 'current_user', product: { sku }, transactionReceipt: receipt }), 400);
  }

  function start() {
    emit('context', { theme: options.theme, language: options.language });
    emit('authorized', { token: 'dev' });
    emit('visibility', true);
  }

  window.Twitch = {
    ext: {
      onAuthorized: on('authorized'),
      onContext: on('context'),
      onVisibilityChanged: on('visibility'),
      features: { isBitsEnabled: options.state !== 'bitsOff', onChanged: on('features') },
      bits: {
        getProducts: products,
        useBits,
        onTransactionComplete: on('complete'),
        onTransactionCancelled: on('cancelled'),
        showBitsBalance: () => {},
      },
    },
  };

  window.addEventListener('DOMContentLoaded', () => setTimeout(start, 0));
})();
