// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, mock, test } from 'bun:test';
import { registerServerConfig } from '@bagel/kit/server/config';
import { privateEnv, stubSvelteKit } from '../../../../test/sveltekit';

stubSvelteKit();
privateEnv.SPOTIFY_REDIRECT_URI = 'https://dashboard.test/spotify/callback';
registerServerConfig({ cacheInvalidationPrefix: 'inv' });

let tokenStored = false;
const realNats = await import('@bagel/kit/server/nats');
mock.module('@bagel/kit/server/nats', () => ({
  ...realNats,
  publish: async () => {},
  rpc: async (subject: string) => {
    if (subject.endsWith('.spotify.exchange')) return { refresh_token: 'refresh', scopes: [] };
    if (subject.endsWith('.set')) {
      tokenStored = true;
      return {};
    }
    return { present: tokenStored };
  }
}));
let savedConfigs: Record<string, unknown> | undefined;
const patches: { name: string; isEnabled: boolean; partial: Record<string, unknown> }[] = [];
const realCommandsStore = await import('#lib/server/commands-store');
mock.module('#lib/server/commands-store', () => ({
  ...realCommandsStore,
  listModulesForEditing: async () => (savedConfigs ? [{ name: 'songqueue', is_enabled: false, configs: savedConfigs }] : []),
  patchModule: async (p: { name: string; isEnabled: boolean; partial: Record<string, unknown> }) => {
    patches.push({ name: p.name, isEnabled: p.isEnabled, partial: p.partial });
    return { rev: 1, conflict: false, synced: true };
  }
}));

const { GET } = await import('./+server');

async function callback(back: string | undefined): Promise<string> {
  const jar: Record<string, string | undefined> = { spotify_oauth_state: 's', spotify_oauth_return: back };
  const event = {
    url: new URL('https://dashboard.test/spotify/callback?code=c&state=s'),
    cookies: { get: (name: string) => jar[name], delete: () => {} },
    locals: { session: { user_id: '7' }, locale: 'en' } as unknown as App.Locals
  };
  try {
    await (GET as unknown as (e: typeof event) => Promise<Response>)(event);
  } catch (thrown) {
    return (thrown as { location: string }).location;
  }
  throw new Error('callback did not redirect');
}

const savedSr = { enabled: false, perm: 'mod', allowOffline: true };

test.each([
  {
    name: 'a first connect turns song requests on with live only defaults',
    stored: false,
    configs: undefined,
    want: [{ name: 'songqueue', isEnabled: true, partial: { sr: { enabled: true, perm: 'everyone', allowOffline: false } } }]
  },
  {
    name: 'a first connect keeps saved song request settings',
    stored: false,
    configs: { sr: savedSr, quotas: { everyone: 2 } },
    want: [{ name: 'songqueue', isEnabled: true, partial: {} }]
  },
  { name: 'a reconnect keeps the switch as it was', stored: true, configs: undefined, want: [] },
  { name: 'a connect started during onboarding returns to welcome', stored: true, configs: undefined, want: [], back: '/welcome' },
  { name: 'an unknown return falls back to song requests', stored: true, configs: undefined, want: [], back: 'https://evil.test' }
])('$name', async ({ stored, configs, want, back }) => {
  tokenStored = stored;
  savedConfigs = configs;
  patches.length = 0;
  const landing = back === '/welcome' ? '/welcome' : '/songqueue';
  expect(await callback(back)).toBe(`${landing}?connected=1`);
  expect(patches).toEqual([...want]);
});
