// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, mock, test } from 'bun:test';
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';
import * as svelte from 'svelte';
import { render } from 'svelte/server';
import { defaultPoweredConfig } from '@bagel/kit/overlays';
import { stubSvelteKit } from '../../../../test/sveltekit';

stubSvelteKit();
const { translate } = await import('@bagel/kit/i18n');
const english = {
  t: (key: string, params?: Record<string, string | number>) => translate('en', key, params),
  tl: () => [],
  locale: 'en'
};
mock.module('@bagel/kit/i18n/context', () => ({
  getI18n: () => english,
  setI18n: () => english
}));
mock.module('#lib/autosave.svelte', () => ({
  Autosave: class {
    status = {};
    revision = 0;
    schedule() {}
    flush() {}
    reset() {}
  }
}));

const uiSvelte = createRequire(import.meta.resolve('@bagel/ui/svelte/Input.svelte')).resolve('svelte');
if (uiSvelte !== fileURLToPath(import.meta.resolve('svelte'))) mock.module(uiSvelte, () => svelte);

const { default: OverlaysPage } = await import('./+page.svelte');

const system = { id: 7, kind: 'system', template: 'powered', name: 'Powered by Bagel', revision: 3 };
const custom = { id: 8, kind: 'custom', name: 'Starting scene', revision: 1 };
const powered = {
  id: 7,
  config: { ...defaultPoweredConfig(), show_seconds: 12, directions: ['left'], align: 'center' },
  revision: 3
};

function renderPage(data: Record<string, unknown>) {
  return render(OverlaysPage, { props: { data: { overlays: [system], ...data } } as never }).body;
}

async function attributes(html: string, selector: string) {
  const found: Record<string, string>[] = [];
  await new HTMLRewriter().on(selector, {
    element(el) {
      found.push(Object.fromEntries(el.attributes));
    }
  }).transform(new Response(html)).text();
  return found;
}

test.each([
  { premium: true, flag: '1' },
  { premium: false, flag: '0' }
])('previews the saved look with premium=$flag and no token', async ({ premium, flag }) => {
  const html = renderPage({ readOnly: false, powered, isPremium: premium });
  const [frame] = await attributes(html, 'iframe');
  const src = new URL((frame?.src ?? '').replaceAll('&amp;', '&'));
  expect([src.origin + src.pathname, Object.fromEntries(src.searchParams)]).toEqual([
    'https://overlay.itsbagelbot.com/powered', { preview: '1', show: '12', from: 'left', align: 'center', premium: flag }
  ]);
});

test('the entry edge is a single choice with the saved edge checked', async () => {
  const html = renderPage({ readOnly: false, powered, isPremium: false });
  const [group] = await attributes(html, '[role="radiogroup"][aria-label="Comes in from"]');
  const edges = await attributes(html, '[role="radiogroup"][aria-label="Comes in from"] button[role="radio"]');
  expect([Boolean(group), edges.map((edge) => edge['aria-checked'])]).toEqual([true, ['false', 'false', 'true', 'false']]);
});

test.each([
  { name: 'a delegate', data: { readOnly: true, overlays: null, powered: null }, text: 'Only the channel owner can change overlays.' },
  { name: 'an unavailable owner', data: { readOnly: false, overlays: null, powered: null }, text: 'Overlay settings are unavailable.' }
])('shows a notice and no controls for $name', ({ data, text }) => {
  const html = renderPage({ ...data, isPremium: false });
  expect([html.includes(text), html.includes('<iframe')]).toEqual([true, false]);
});

const songsSystem = { id: 9, kind: 'system', template: 'songqueue', name: 'Song requests', revision: 2 };
const songs = { id: 9, songs: { style: 'strip', up_next: false }, revision: 2 };

const addCases: { name: string; overlays: object[]; disabled: boolean[] }[] = [
  { name: 'none added', overlays: [], disabled: [false, false] },
  { name: 'Powered by Bagel added', overlays: [system], disabled: [true, false] },
  { name: 'Song requests added', overlays: [songsSystem], disabled: [false, true] },
  { name: 'both added', overlays: [system, songsSystem], disabled: [true, true] }
];

test.each(addCases)('each add button stays in the page and is disabled once its overlay exists when $name', async ({ overlays, disabled }) => {
  const html = renderPage({ readOnly: false, overlays, powered: null, songs: null, isPremium: false });
  const buttons = await attributes(html, 'form[action="?/add"] button');
  const templates = await attributes(html, 'form[action="?/add"] input[name="template"]');
  expect([buttons.map((button) => 'disabled' in button), templates.map((input) => input.value)]).toEqual([
    disabled, ['powered', 'songqueue']
  ]);
});

test('previews the saved song look with the style and the up next switch', async () => {
  const html = renderPage({ readOnly: false, overlays: [system, songsSystem], powered, songs, isPremium: false });
  const frames = await attributes(html, 'iframe');
  const src = new URL((frames[1]?.src ?? '').replaceAll('&amp;', '&'));
  expect([frames.length, src.origin + src.pathname, Object.fromEntries(src.searchParams)]).toEqual([
    2, 'https://overlay.itsbagelbot.com/o', { preview: 'songqueue', style: 'strip', upnext: '0' }
  ]);
});

test('the song style is a single choice of three with the saved style checked and the up next switch off', async () => {
  const html = renderPage({ readOnly: false, overlays: [songsSystem], powered: null, songs, isPremium: false });
  const styles = await attributes(html, '[role="radiogroup"][aria-label="Style"] input[type="radio"]');
  const toggles = await attributes(html, 'button[role="switch"]');
  expect([styles.map((style) => [style.value, 'checked' in style]), toggles.map((toggle) => toggle['aria-checked'])]).toEqual([
    [['glass', false], ['strip', true], ['deck', false]], ['false']
  ]);
  expect(['Glass', 'Strip', 'Deck', 'Song requests'].map((label) => html.includes(label))).toEqual([true, true, true, true]);
});

test('shows no song settings before the overlay is added', () => {
  const html = renderPage({ readOnly: false, overlays: [system], powered, songs: null, isPremium: false });
  expect(html.includes('id="songs-title"')).toBe(false);
});

test('lists each overlay with a replace action and deletes only custom ones', async () => {
  const html = renderPage({ readOnly: false, overlays: [system, custom], powered, isPremium: true });
  const replaced = await attributes(html, 'form[action="?/rotate"] input[name="id"]');
  expect([replaced.map((input) => input.value), html.includes('Powered by Bagel'), html.includes('Starting scene')]).toEqual([['7', '8'], true, true]);
  expect(html.match(/>Delete</g)).toHaveLength(1);
});

test('no custom overlay entry is offered', async () => {
  const links = await attributes(renderPage({ readOnly: false, overlays: [], powered: null, isPremium: true }), 'a[href="/overlays/custom"]');
  expect(links).toEqual([]);
});
