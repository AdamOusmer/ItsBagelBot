// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { beforeEach, expect, test } from 'bun:test';
import { TERMS_VERSION } from '@bagel/kit/consent';
import { privateEnv, stubSvelteKit } from '../../../test/sveltekit';
import { isReplayRoute, replayInit } from '#lib/session-replay';

stubSvelteKit();
const { sessionReplay } = await import('./session-replay');

type Session = { user_id: string; delegate_of?: string; impersonator_id?: string };
type Account = { sessionReplay?: boolean; termsVersion?: string };

const owner = { user_id: '1' };
const chose = { sessionReplay: true, termsVersion: TERMS_VERSION };

function replayFor(session: Session | null, account: Account | null) {
  const accountState = account ? { value: { onboarded: true, ...account } } : undefined;
  return sessionReplay({ session, accountState } as never);
}

beforeEach(() => Object.assign(privateEnv, { NR_ACCOUNT_ID: '100', NR_BROWSER_APPLICATION_ID: '200', NR_BROWSER_LICENSE_KEY: 'NRJS-key' }));

test.each([
  { name: 'an owner who chose recording is recorded', session: owner, account: chose, want: true },
  { name: 'an owner who never chose is not recorded', session: owner, account: { termsVersion: TERMS_VERSION }, want: false },
  { name: 'an owner who turned it off is not recorded', session: owner, account: { ...chose, sessionReplay: false }, want: false },
  { name: 'a choice under older terms is not recorded', session: owner, account: { ...chose, termsVersion: '2026-10' }, want: false },
  { name: 'an unread account state is not recorded', session: owner, account: null, want: false },
  { name: 'staff view-as is never recorded', session: { ...owner, impersonator_id: '9' }, account: chose, want: false },
  { name: 'a delegate is never recorded', session: { user_id: '7', delegate_of: '1' }, account: chose, want: false },
  { name: 'signed out is never recorded', session: null, account: chose, want: false }
])('$name', ({ session, account, want }) => {
  expect(replayFor(session, account) !== null).toBe(want);
});

test('an unconfigured browser app turns replay off', () => {
  delete privateEnv.NR_BROWSER_LICENSE_KEY;
  expect(replayFor(owner, chose)).toBeNull();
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
