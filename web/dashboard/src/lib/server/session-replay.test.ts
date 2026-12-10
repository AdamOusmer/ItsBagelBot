// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { beforeEach, expect, test } from 'bun:test';
import { privateEnv, stubSvelteKit } from '../../../test/sveltekit';
import { isReplayRoute, replayInit } from '#lib/session-replay';

stubSvelteKit();
const { sessionReplay } = await import('./session-replay');

type Session = { user_id: string; delegate_of?: string; impersonator_id?: string };

function replayFor(session: Session | null, country?: string) {
  const headers = country === undefined ? undefined : { 'cf-ipcountry': country };
  return sessionReplay({ session } as never, new Request('https://dash.example/welcome', { headers }));
}

beforeEach(() => Object.assign(privateEnv, { NR_ACCOUNT_ID: '100', NR_BROWSER_APPLICATION_ID: '200', NR_BROWSER_LICENSE_KEY: 'NRJS-key' }));

test.each([
  { name: 'owner in the US records without asking', session: { user_id: '1' }, country: 'US', want: false },
  { name: 'owner in Canada must opt in', session: { user_id: '1' }, country: 'CA', want: true },
  { name: 'owner in France must opt in', session: { user_id: '1' }, country: 'FR', want: true },
  { name: 'owner in the UK must opt in', session: { user_id: '1' }, country: 'gb', want: true },
  { name: 'owner behind Tor must opt in', session: { user_id: '1' }, country: 'T1', want: true },
  { name: 'unknown country must opt in', session: { user_id: '1' }, country: 'XX', want: true },
  { name: 'missing country header must opt in', session: { user_id: '1' }, country: undefined, want: true },
  { name: 'staff view-as is never recorded', session: { user_id: '1', impersonator_id: '9' }, country: 'CA', want: null },
  { name: 'a delegate is never recorded', session: { user_id: '7', delegate_of: '1' }, country: 'CA', want: null },
  { name: 'signed out is never recorded', session: null, country: 'CA', want: null }
])('$name', ({ session, country, want }) => {
  expect(replayFor(session, country)?.consentRequired ?? null).toBe(want);
});

test('an unconfigured browser app turns replay off', () => {
  delete privateEnv.NR_BROWSER_LICENSE_KEY;
  expect(replayFor({ user_id: '1' }, 'CA')).toBeNull();
});

test.each([
  { route: '/welcome', want: true },
  { route: '/welcome/import', want: true },
  { route: '/spotify/callback', want: false },
  { route: '/(app)/songqueue', want: true },
  { route: '/(app)/billing', want: false },
  { route: '/(app)/settings', want: false },
  { route: '/(public)/queue', want: false },
  { route: '/(app)', want: false },
  { route: null, want: false }
])('replay route $route is $want', ({ route, want }) => {
  expect(isReplayRoute(route)).toBe(want);
});

test('OAuth code and state never leave the browser in a recorded URL', () => {
  const [rule] = replayInit().obfuscate;
  const url = 'https://dash.example/spotify/callback?code=AQB123-x_y&state=s3cr3t#frag';
  expect(url.replace(rule.regex, rule.replacement)).toBe('https://dash.example/spotify/callback?code=redacted&state=redacted#frag');
});
