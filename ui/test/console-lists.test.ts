// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import { expect, test } from 'bun:test';
import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { normalise } from './normalise';
import AttentionList from '../svelte/AttentionList.svelte';
import ListToolbar from '../svelte/ListToolbar.svelte';
import StatRow from '../svelte/StatRow.svelte';
import StatusStrip from '../svelte/StatusStrip.svelte';

const raw = (html: string) => createRawSnippet(() => ({ render: () => html }));
const html = (block: any, props: Record<string, unknown>) => normalise(render(block, { props }).body);

const issue = { id: 'bot', text: 'The bot is offline.', cta: 'Reconnect', href: '/settings' };
const strip = { label: 'Status', loadingText: 'Checking', children: raw('<a href="/x">Act</a>') };
const search = raw('<input type="search">');

test.each([
  ['StatRow', StatRow, { stats: [] }, 'bb-stat-row'],
  ['ListToolbar', ListToolbar, { searchField: search, filters: raw('<b>f</b>') }, 'bb-list-toolbar'],
  ['StatusStrip', StatusStrip, { ...strip, title: 'Fine' }, 'bb-status-strip'],
  ['AttentionList', AttentionList, { heading: 'Attention', issues: [issue] }, 'bb-attention'],
])('%s: a caller class and unknown attributes reach the outer element', (_name, block, props, root) => {
  const outer = html(block, { ...props, class: 'mine', 'data-test': 'yes' }).match(/^(?:<!--.*?-->)*<[^>]+>/)?.[0];
  expect(outer).toContain(`class="${root} mine"`);
  expect(outer).toContain('data-test="yes"');
});

test('StatRow: a missing value waits as a skeleton while zero is a value', () => {
  const waiting = html(StatRow, { stats: [{ label: 'Users', value: undefined }] });
  const zero = html(StatRow, { stats: [{ label: 'Users', value: '0' }] });
  expect(waiting).toContain('bb-skel');
  expect(zero).not.toContain('bb-skel');
  expect(zero).toContain('>0</dd>');
});

test('AttentionList: nothing to report leaves nothing on the page', () => {
  expect(html(AttentionList, { heading: 'Attention', issues: [] })).not.toContain('bb-attention');
});

test('StatusStrip: actions stay in place but out of reach until the status is known', () => {
  expect(html(StatusStrip, { ...strip, title: undefined })).toMatch(/bb-status-strip__actions is-loading" inert/);
  expect(html(StatusStrip, { ...strip, title: 'Fine' })).not.toContain('inert');
});
