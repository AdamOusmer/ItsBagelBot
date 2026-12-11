// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { afterEach, expect, mock, spyOn, test } from 'bun:test';
import { POWERED_ORIGIN, defaultPoweredConfig } from '@bagel/kit/overlays';
import { stubSvelteKit } from '../../../../../test/sveltekit';

stubSvelteKit();
mock.module('#lib/server/alpha', () => ({ alphaOnly: (handler: unknown) => handler, alphaActions: (actions: unknown) => actions }));
mock.module('#lib/server/edge-purge', () => ({
  schedulePurgeChannel: () => {},
  scheduleLeaderboardPurge: () => {}
}));

const bus = await import('@bagel/kit/server/nats');
const { READ_TIMEOUT_MS, WRITE_TIMEOUT_MS } = await import('@bagel/kit/server/service');
const { actions, load } = await import('./+page.server');

const owner = { user_id: '42' };
const delegate = { user_id: '95', delegate_of: '42', sections: ['modules'] };
const songs = { style: 'deck', up_next: false };
const system = { id: 7, kind: 'system', template: 'songqueue', name: 'Song requests', revision: 9 };
const listReply = { overlays: [system] };
const getReply = { ...system, document: { songs } };
const form = { id: '7', style: 'deck', up_next: '0', expected_rev: '9' };
const loaded = { previewOrigin: POWERED_ORIGIN, songs: { id: 7, config: defaultPoweredConfig(), songs, revision: 9 } };

afterEach(() => mock.restore());

type Action = 'savesongs' | 'rotate';

function post(action: Action, session: object | null, fields: Record<string, string> = {}) {
  return actions[action]({
    request: new Request(`https://dashboard.test/overlays/songqueue?/${action}`, { method: 'POST', body: new URLSearchParams(fields) }),
    locals: { session, locale: 'en' },
    setHeaders: () => {}
  } as never);
}

async function redirected(run: unknown) {
  const thrown = await Promise.resolve(run).then(() => null, (err: { status?: number; location?: string }) => err);
  return [thrown?.status, thrown?.location];
}

test('loads the song settings for an owner', async () => {
  const rpc = spyOn(bus, 'rpc').mockResolvedValueOnce(listReply).mockResolvedValueOnce(getReply);
  expect(await load({ locals: { session: owner, locale: 'en' } } as never)).toEqual(loaded);
  expect(rpc.mock.calls).toEqual([
    ['rpc.overlays.overlay.list', { user_id: '42' }, READ_TIMEOUT_MS],
    ['rpc.overlays.overlay.get', { user_id: '42', id: 7 }, READ_TIMEOUT_MS]
  ]);
});

test.each([
  { name: 'a failed list', replies: [new Error('timeout')], calls: 1 },
  { name: 'a failed settings read', replies: [listReply, new Error('timeout')], calls: 2 }
])('loads empty settings for an owner with $name', async ({ replies, calls }) => {
  const rpc = spyOn(bus, 'rpc');
  for (const reply of replies) {
    if (reply instanceof Error) rpc.mockRejectedValueOnce(reply);
    else rpc.mockResolvedValueOnce(reply);
  }
  expect(await load({ locals: { session: owner, locale: 'en' } } as never)).toEqual({ ...loaded, songs: null });
  expect(rpc).toHaveBeenCalledTimes(calls);
});

const exitCases: { name: string; session: object | null; reply: object; want: (string | number)[] }[] = [
  { name: 'no song overlay yet', session: owner, reply: { overlays: [] }, want: [302, '/overlays/hub'] },
  { name: 'a delegate', session: delegate, reply: {}, want: [302, '/overlays/hub'] },
  { name: 'no session', session: null, reply: {}, want: [302, '/login?next=%2Foverlays%2Fsongqueue'] }
];

test.each(exitCases)('sends $name back out of the settings page', async ({ session, reply, want }) => {
  spyOn(bus, 'rpc').mockResolvedValue(reply);
  expect(await redirected(load({ locals: { session, locale: 'en' } } as never))).toEqual(want);
});

test('saves the whole song config with the expected revision', async () => {
  const rpc = spyOn(bus, 'rpc').mockResolvedValueOnce({ ...getReply, revision: 10 });
  expect(await post('savesongs', owner, form)).toEqual({ ok: true, rev: 10 });
  expect(rpc.mock.calls).toEqual([['rpc.overlays.overlay.save', { user_id: '42', id: 7, songs, revision: 9 }, WRITE_TIMEOUT_MS]]);
});

test('refuses an unknown style before calling the owner', async () => {
  const rpc = spyOn(bus, 'rpc');
  expect(await post('savesongs', owner, { ...form, style: 'neon' })).toMatchObject({ status: 400, data: { error: 'Pick a style.' } });
  expect(rpc).not.toHaveBeenCalled();
});

test.each([
  { code: 'conflict', want: { status: 409, data: { conflict: true } } },
  { code: 'invalid', want: { status: 400, data: { error: expect.any(String) } } },
  { code: 'internal', want: { status: 503, data: { error: expect.any(String) } } }
])('maps a $code refusal from the owner', async ({ code, want }) => {
  spyOn(bus, 'rpc').mockRejectedValueOnce(new bus.RpcError('refused', code));
  expect(await post('savesongs', owner, form)).toMatchObject(want);
});

test('replacing the link returns the id, the one-time link and the revision', async () => {
  const url = 'https://overlay.itsbagelbot.com/o#BBBB';
  const rpc = spyOn(bus, 'rpc').mockResolvedValueOnce({ ...system, url, revision: 10 });
  expect(await post('rotate', owner, { id: '7' })).toEqual({ id: 7, url, revision: 10 });
  expect(rpc.mock.calls).toEqual([['rpc.overlays.overlay.rotate', { user_id: '42', id: 7 }, WRITE_TIMEOUT_MS]]);
});

test.each([
  { name: 'no session', session: null, status: 401 },
  { name: 'a delegate', session: delegate, status: 403 }
])('$name is refused on every action without calling the owner', async ({ session, status }) => {
  const rpc = spyOn(bus, 'rpc');
  const refusals = await Promise.all((['savesongs', 'rotate'] as const).map((action) => post(action, session, form)));
  expect(refusals.map((refusal) => (refusal as { status: number }).status)).toEqual([status, status]);
  expect(rpc).not.toHaveBeenCalled();
});
