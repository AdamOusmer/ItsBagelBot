// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

'use strict';

const API = 'https://overlay.itsbagelbot.com/pet';
const NOBODY = 'nobody.webp';
const POLL_MS = 60000;
const TICK_MS = 200;
const MESSAGE_MS = 6000;
const RECEIPT_WAITS_S = [1, 2, 4, 8, 15, 30, 60, 60];

const state = {
  view: 'loading',
  pet: null,
  catalog: {},
  lang: 'en',
  wanted: '',
  token: '',
  waiters: [],
  loadedAt: 0,
  bitsEnabled: false,
  prices: {},
  waits: {},
  message: null,
  looked: false,
};

let pollTimer = 0;
let tickTimer = 0;
let messageTimer = 0;

const byId = (id) => document.getElementById(id);

function pickLanguage(code) {
  const wanted = String(code || '').toLowerCase();
  const base = wanted.split('-')[0];
  const known = [wanted, base, base === 'pt' ? 'pt-br' : 'en'];
  return known.find((lang) => lang in state.catalog) || 'en';
}

function setLanguage(code) {
  state.lang = pickLanguage(code);
  document.documentElement.lang = state.lang;
}

async function loadCopy() {
  const res = await fetch('locales.json');
  state.catalog = await res.json();
  setLanguage(state.wanted || new URLSearchParams(location.search).get('language'));
}

function t(key, vars = {}) {
  const own = state.catalog[state.lang] || {};
  const line = own[key] ?? state.catalog.en?.[key] ?? '';
  return line.replace(/\{(\w+)\}/g, (match, name) => vars[name] ?? match);
}

function setText(node, text) {
  if (node.textContent !== text) node.textContent = text;
}

function setPicture(image, source) {
  if (image.getAttribute('src') !== source) image.src = source;
}

const addressOf = (picture) => new URL(picture, API).href;

function paintCopy() {
  document.querySelectorAll('[data-text]').forEach((node) => setText(node, t(node.dataset.text)));
  document.querySelectorAll('[data-label]').forEach((node) => node.setAttribute('aria-label', t(node.dataset.label)));
}

function nextToken(used) {
  if (state.token !== used) return Promise.resolve();
  return new Promise((resolve) => state.waiters.push(resolve));
}

function useToken(token) {
  state.token = token;
  state.waiters.splice(0).forEach((resolve) => resolve());
}

async function send(path, payload) {
  const options = { headers: { Authorization: `Bearer ${state.token}` } };
  if (payload) {
    options.headers['Content-Type'] = 'application/json';
    Object.assign(options, { method: 'POST', body: JSON.stringify(payload) });
  }
  try {
    const res = await fetch(API + path, options);
    const body = res.status === 204 ? {} : await res.json().catch(() => ({}));
    return { status: res.status, body };
  } catch {
    return { status: 0, body: {} };
  }
}

async function request(path, payload) {
  const used = state.token;
  const res = await send(path, payload);
  if (res.status !== 401) return res;
  await nextToken(used);
  return send(path, payload);
}

function schedulePoll() {
  clearTimeout(pollTimer);
  if (state.view === 'asleep' || state.view === 'down') pollTimer = setTimeout(load, POLL_MS);
}

function setView(view) {
  if (view !== 'awake') state.message = null;
  state.view = view;
  schedulePoll();
  render();
}

function viewFor(res) {
  if (res.status === 404) return 'none';
  if (res.status !== 200) return 'down';
  state.pet = res.body;
  return res.body.awake ? 'awake' : 'asleep';
}

async function load() {
  const { lang } = state;
  const res = await request(`?language=${lang}`);
  if (state.lang !== lang) return load();
  state.loadedAt = Date.now();
  setView(viewFor(res));
}

function show(message) {
  clearTimeout(messageTimer);
  state.message = message;
  render();
}

function say(message) {
  show(message);
  messageTimer = setTimeout(show, MESSAGE_MS, null);
}

function sayAct(message) {
  say({ ...message, look: !state.looked });
  state.looked = true;
}

function remaining(id) {
  const wait = state.waits[id];
  return wait ? Math.max(0, wait.until - Date.now()) : 0;
}

function tick() {
  if (Object.keys(state.waits).some(remaining)) return render();
  clearInterval(tickTimer);
  tickTimer = 0;
  state.waits = {};
  render();
}

function startWait(id, seconds) {
  state.waits[id] = { total: seconds * 1000, until: Date.now() + seconds * 1000 };
  tickTimer ||= setInterval(tick, TICK_MS);
}

function replay(node, name) {
  node.classList.remove(name);
  void node.offsetWidth;
  node.classList.add(name);
}

function dropPicture(picture) {
  setPicture(byId('drop'), addressOf(picture));
  replay(byId('drop'), 'go');
}

function react({ effect, picture }) {
  replay(byId('pet'), 'squash');
  if (effect === 'drop') return dropPicture(picture);
  replay(byId('hearts'), 'go');
}

function giveUp(act) {
  delete state.waits[act.id];
  state.message = null;
}

const ACT_ANSWERS = {
  204: () => {},
  400: (act) => {
    giveUp(act);
    say({ key: 'failed' });
  },
  403: (act) => {
    giveUp(act);
    state.pet.clicks = false;
    render();
  },
  404: (act) => {
    giveUp(act);
    setView('none');
  },
  409: (act) => {
    giveUp(act);
    setView('asleep');
  },
  429: (act, { wait }) => {
    startWait(act.id, wait);
    say({ key: 'wait', vars: { seconds: wait } });
  },
};

function answerAct(act, res) {
  const answer = ACT_ANSWERS[res.status];
  if (answer) return answer(act, res.body);
  giveUp(act);
  setView('down');
}

function canPlay() {
  return state.view === 'awake' && state.pet.clicks;
}

async function play(act) {
  react(act);
  startWait(act.id, act.wait);
  sayAct({ text: act.line });
  answerAct(act, await request('/act', { act: act.id }));
}

function touch() {
  if (!canPlay()) return;
  const act = state.pet.touch;
  if (remaining(act.id)) return react(act);
  play(act);
}

function press(id) {
  if (canPlay() && !remaining(id)) play(state.pet.acts.find((act) => act.id === id));
}

function snacksForSale() {
  const snacks = state.pet?.snacks ?? [];
  return snacks
    .filter(({ id }) => state.prices[id])
    .sort((a, b) => state.prices[a.id] - state.prices[b.id]);
}

function shelfOpen() {
  const ready = state.view === 'awake' && state.bitsEnabled;
  return ready && state.pet.bits && snacksForSale().length > 0;
}

function offers(sku) {
  return shelfOpen() && snacksForSale().some(({ id }) => id === sku);
}

async function loadPrices() {
  if (!state.bitsEnabled) return render();
  const products = await Twitch.ext.bits.getProducts();
  state.prices = Object.fromEntries(products.map(({ sku, cost }) => [sku, Number(cost.amount)]));
  render();
}

function refreshBits() {
  const enabled = Boolean(Twitch.ext.features.isBitsEnabled);
  const changed = enabled !== state.bitsEnabled;
  state.bitsEnabled = enabled;
  if (changed) loadPrices();
}

async function useSnack(sku) {
  if (!offers(sku)) return;
  say({ key: 'checking' });
  await load();
  if (!offers(sku)) return;
  state.message = null;
  render();
  Twitch.ext.bits.useBits(sku);
}

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function worthRetrying(status) {
  return status === 0 || status >= 500;
}

async function deliver(receipt) {
  for (const seconds of RECEIPT_WAITS_S) {
    const { status } = await request('/bits', { receipt });
    if (status === 204) return true;
    if (!worthRetrying(status)) return false;
    await sleep(seconds * 1000);
  }
  return false;
}

function celebrate(snack) {
  if (snack) dropPicture(snack.picture);
  replay(byId('hearts'), 'go');
}

async function onBitsUsed({ product, initiator, transactionReceipt }) {
  const mine = initiator === 'current_user';
  if (state.view !== 'awake' && !mine) return;
  const snack = state.pet?.snacks.find(({ id }) => id === product.sku);
  celebrate(snack);
  if (!mine) return say({ key: 'bitsOther' });
  sayAct({ key: snack ? 'bitsMine' : 'bitsOther', vars: { snack: snack?.label } });
  if (!(await deliver(transactionReceipt))) show({ key: 'snackLost' });
}

function messageText({ text, key, vars, look }) {
  const line = text ?? t(key, { name: state.pet.name, ...vars });
  return look ? `${line} ${t('look')}` : line;
}

const VIEW_LINES = { loading: 'loading', none: 'noPet', asleep: 'asleep', down: 'down' };

function statusText() {
  if (state.view !== 'awake') return t(VIEW_LINES[state.view], { name: state.pet?.name ?? '' });
  if (state.message) return messageText(state.message);
  return t(state.pet.clicks ? 'ready' : 'clicksOff', { name: state.pet.name });
}

function renderPet() {
  const pet = state.pet;
  const shown = Boolean(pet) && state.view !== 'none';
  const name = shown ? pet.name : '';
  byId('toy').dataset.pet = shown ? 'yes' : 'no';
  const image = byId('petImage');
  setPicture(image, shown ? addressOf(pet.picture) : NOBODY);
  image.alt = shown ? t('petAlt', { name }) : '';
  setText(byId('petName'), name);
  const button = byId('pet');
  button.setAttribute('aria-label', shown ? t('petAction', { name }) : t('noPet'));
  button.setAttribute('aria-disabled', String(!canPlay()));
}

function makeButton(template, onPress) {
  const button = byId(template).content.firstElementChild.cloneNode(true);
  button.addEventListener('click', () => onPress(button.dataset.id));
  return button;
}

const makeAct = () => makeButton('actButton', press);

function makeSnack() {
  const button = makeButton('snackButton', useSnack);
  button.addEventListener('pointerenter', () => Twitch.ext.bits.showBitsBalance());
  return button;
}

function renderAct(button, { id, label, picture }) {
  const left = remaining(id);
  const seconds = Math.ceil(left / 1000);
  button.dataset.id = id;
  setPicture(button.querySelector('img'), addressOf(picture));
  setText(button.querySelector('.label'), label);
  button.classList.toggle('waiting', left > 0);
  button.setAttribute('aria-disabled', String(!canPlay() || left > 0));
  button.querySelector('circle').style.strokeDashoffset = left ? 100 - (100 * left) / state.waits[id].total : 100;
  setText(button.querySelector('.secs'), left ? t('seconds', { seconds }) : '');
}

function renderSnack(button, { id, label, picture }) {
  const cost = t('bitsCost', { amount: state.prices[id] });
  button.dataset.id = id;
  setPicture(button.querySelector('img'), addressOf(picture));
  setText(button.querySelector('.snack-name'), label);
  setText(button.querySelector('.cost'), cost);
  button.setAttribute('aria-label', `${label}, ${cost}`);
}

function renderRow(row, items, make, paint) {
  while (row.children.length > items.length) row.lastElementChild.remove();
  while (row.children.length < items.length) row.append(make());
  items.forEach((item, i) => paint(row.children[i], item));
}

function render() {
  const toy = byId('toy');
  if (!toy) return;
  toy.dataset.state = state.view;
  toy.dataset.play = canPlay() ? 'on' : 'off';
  paintCopy();
  renderPet();
  setText(byId('status'), statusText());
  renderRow(byId('acts'), state.pet?.acts ?? [], makeAct, renderAct);
  byId('shelf').classList.toggle('closed', !shelfOpen());
  renderRow(byId('shelf'), snacksForSale(), makeSnack, renderSnack);
}

function onContext(context) {
  if (context.theme) document.documentElement.dataset.theme = context.theme;
  if (!context.language) return;
  state.wanted = context.language;
  setLanguage(context.language);
  render();
}

function onToyContext(context) {
  const before = state.lang;
  onContext(context);
  if (state.loadedAt && state.lang !== before) load();
}

function rollSideways(event) {
  const row = event.currentTarget;
  const before = row.scrollLeft;
  row.scrollLeft += event.deltaY;
  if (row.scrollLeft !== before) event.preventDefault();
}

function bindToy() {
  byId('pet').addEventListener('click', touch);
  byId('acts').addEventListener('wheel', rollSideways, { passive: false });
  byId('shelf').addEventListener('wheel', rollSideways, { passive: false });
}

function onVisibility(visible) {
  if (visible && Date.now() - state.loadedAt > POLL_MS) load();
}

function startToy() {
  const copy = loadCopy().then(render);
  let authorized = false;
  bindToy();
  Twitch.ext.onContext(onToyContext);
  Twitch.ext.onVisibilityChanged(onVisibility);
  Twitch.ext.features.onChanged(refreshBits);
  Twitch.ext.bits.onTransactionComplete(onBitsUsed);
  Twitch.ext.bits.onTransactionCancelled(() => render());
  Twitch.ext.onAuthorized((auth) => {
    useToken(auth.token);
    refreshBits();
    if (authorized) return;
    authorized = true;
    copy.then(load);
  });
}

if (document.body.dataset.view !== 'config') startToy();
