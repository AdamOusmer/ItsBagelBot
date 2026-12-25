// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { afterAll, beforeEach, describe, expect, mock, spyOn, test } from 'bun:test';

type AccountId = '101' | '202' | '';
type Page = { props: { accountId?: AccountId } };

const handlers: Record<string, (event: { detail: { page: Page } }) => void> = {};
const stored = new Map<string, string>();
let served: Page = { props: {} };
let historiesStarted = 0;

mock.module('virtual:bagel-i18n', () => ({ locales: ['en'], localeNames: {}, urls: {}, loaders: {}, sliced: true }));
mock.module('@inertiajs/core', () => ({ getInitialPageFromDOM: (id: string) => (id === 'app' ? served : null) }));
mock.module('@inertiajs/svelte', () => ({
  page: { url: '/', component: '', props: {}, version: null },
  router: {
    on: (name: string, run: (typeof handlers)[string]) => (handlers[name] = run),
    clearHistory: () => (historiesStarted += 1)
  }
}));

const names = ['location', 'document', 'sessionStorage', 'addEventListener', 'setInterval'] as const;
const browser = Object.fromEntries(names.map((name) => [name, globalThis[name]]));
Object.assign(globalThis, {
  location: new URL('http://localhost/'),
  document: { addEventListener: () => {}, body: { dataset: { sveltekitPreloadData: 'off' } } },
  sessionStorage: {
    getItem: (key: string) => stored.get(key) ?? null,
    setItem: (key: string, value: string) => stored.set(key, value)
  },
  addEventListener: () => {},
  setInterval: () => 0
});

const { installSvelteKitShim } = await import('../inertia/index');
afterAll(() => Object.assign(globalThis, browser));

const pageOf = (accountId: AccountId): Page => ({ props: { accountId } });

function load(accountId: AccountId) {
  served = pageOf(accountId);
  installSvelteKitShim({ routes: {}, preload: async () => undefined });
}

const visit = (accountId: AccountId) => handlers.beforeUpdate!({ detail: { page: pageOf(accountId) } });

beforeEach(() => {
  stored.clear();
  load('101');
  historiesStarted = 0;
});

describe.each([
  ['a page load', load],
  ['a visit inside the page', visit]
] as const)('%s', (_name, open) => {
  test.each([
    ['of another account starts a new history', ['202'], 1],
    ['of the account that came back starts a new history', ['202', '101'], 2],
    ['of the same account keeps the history', ['101', '101'], 0],
    ['while signed out starts a new history', ['', '101'], 2]
  ] as [string, AccountId[], number][])('%s', (_rule, accounts, started) => {
    accounts.forEach(open);
    expect(historiesStarted).toBe(started);
  });
});

test('the first page of a tab starts a new history', () => {
  stored.clear();
  load('101');
  expect(historiesStarted).toBe(1);
});

test('the app starts when the browser refuses site storage', () => {
  const read = spyOn(sessionStorage, 'getItem').mockImplementation(() => {
    throw new Error('refused');
  });
  delete handlers.networkError;
  try {
    load('101');
  } finally {
    read.mockRestore();
  }
  expect(handlers.networkError).toBeDefined();
});
