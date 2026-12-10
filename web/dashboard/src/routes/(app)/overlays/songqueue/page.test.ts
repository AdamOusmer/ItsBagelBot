// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, mock, test } from 'bun:test';
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';
import * as svelte from 'svelte';
import { render } from 'svelte/server';
import { stubSvelteKit } from '../../../../../test/sveltekit';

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

const { default: SongsPage } = await import('./+page.svelte');

const songs = { id: 7, songs: { style: 'deck', up_next: true }, revision: 3 };

function renderPage(data: Record<string, unknown>) {
  return render(SongsPage, { props: { data: { songs, ...data } } as never }).body;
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

test('previews the saved look with the style and the up next switch, never a token', async () => {
  const [frame] = await attributes(renderPage({}), 'iframe');
  const src = new URL((frame?.src ?? '').replaceAll('&amp;', '&'));
  expect([src.origin + src.pathname, Object.fromEntries(src.searchParams)]).toEqual([
    'https://overlay.itsbagelbot.com/o', { preview: 'songqueue', style: 'deck', upnext: '1' }
  ]);
});

test('the style is a single choice of three with the saved style checked', async () => {
  const styles = await attributes(renderPage({}), '[role="radiogroup"][aria-label="Style"] input[type="radio"]');
  expect(styles.map((style) => [style.value, 'checked' in style])).toEqual([
    ['glass', false], ['strip', false], ['deck', true]
  ]);
});

test('offers a way back to the hub and the replace link action', async () => {
  const html = renderPage({});
  const back = await attributes(html, 'a[href="/overlays/hub"]');
  const forms = await attributes(html, 'form[action="?/rotate"]');
  expect([back.length, forms.length]).toEqual([1, 1]);
});

test('shows a notice and no controls when the settings could not be read', () => {
  const html = renderPage({ songs: null });
  expect([html.includes('Overlay settings are unavailable.'), html.includes('<iframe')]).toEqual([true, false]);
});
