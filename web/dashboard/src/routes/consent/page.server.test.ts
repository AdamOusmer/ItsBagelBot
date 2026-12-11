// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { beforeEach, expect, mock, test } from 'bun:test';
import { TERMS_VERSION } from '@bagel/kit/consent';
import { privateEnv, stubSvelteKit } from '../../../test/sveltekit';
import { actionEvent } from '../../../test/analytics';

stubSvelteKit();
const calls: Array<[subject: string, payload: unknown]> = [];
const operations: string[] = [];
const stateGet = 'rpc.dashboard.state_get';
const consentSet = 'rpc.dashboard.consent_set';
const onboardedSet = 'rpc.dashboard.onboarded_set';
let reply: Record<string, unknown>;
let stateReply: Record<string, unknown> | undefined;
let failedSubject: string | undefined;

function recordOperation(subject: string): void {
  operations.push(subject);
  if (subject === failedSubject) throw new Error(`${subject} unavailable`);
}

const published = mock(async (subject: string, _payload: unknown, _options: unknown) => {
  recordOperation(subject);
});
const nats = await import('@bagel/kit/server/nats');
mock.module('@bagel/kit/server/nats', () => ({
  ...nats,
  publish: published,
  rpc: async (subject: string, payload: unknown) => {
    calls.push([subject, payload]);
    recordOperation(subject);
    if (subject === stateGet && stateReply) return stateReply;
    return reply;
  }
}));

const { SUB } = await import('#lib/server/services/subjects');
const { freshAccountState } = await import('#lib/server/services/account-state');
const { setMarketing, setSessionReplay, setTermsConsent } = await import('#lib/server/services/consent');
const { actions, load } = await import('./+page.server');
const UUID = '11111111-2222-4333-8444-555555555555';
const mailingAddress = 'test mailing address';
const marketingSet = `${SUB.dashboard}.marketing_set`;
const replaySet = `${SUB.dashboard}.session_replay_set`;
const reader = (next: string) => new URL(`https://dashboard.itsbagelbot.com/consent?${new URLSearchParams({ next })}`);
const acceptance = { consent: 'yes', terms_version: TERMS_VERSION, request_id: UUID, locale: 'fr' };
const answered = { termsVersion: TERMS_VERSION, onboarded: true, marketingStatus: 'granted', marketingReachable: true, sessionReplay: false };

beforeEach(() => {
  calls.length = 0;
  operations.length = 0;
  published.mockClear();
  reply = { ok: true };
  stateReply = undefined;
  failedSubject = undefined;
  privateEnv.BUSINESS_MAILING_ADDRESS = mailingAddress;
});

test.each([
  { name: 'old Users response', state: { onboarded: true }, version: undefined },
  { name: 'known unaccepted terms', state: { onboarded: true, terms_version: '' }, version: '' }
])('account state preserves the terms version for $name', async ({ state, version }) => {
  stateReply = state;
  expect((await freshAccountState('7')).termsVersion).toBe(version);
});

test.each([
  { name: 'unanswered', wire: null, want: null },
  { name: 'missing from an older Users pod', wire: undefined, want: null },
  { name: 'declined', wire: false, want: false }
])('account state keeps an analytics choice that is $name', async ({ wire, want }) => {
  stateReply = { onboarded: true, session_replay: wire };
  expect((await freshAccountState('7')).sessionReplay).toBe(want);
});

test.each([
  { name: 'owner', identity: {}, terms: '7', settings: '7' },
  { name: 'delegate', identity: { delegate_of: '8' }, terms: '7', settings: '8' },
  { name: 'impersonation', identity: { impersonator_id: '9' }, terms: '7', settings: '7' }
])('consent RPCs forward the authenticated $name context', async ({ identity, terms, settings }) => {
  const session = { ...actionEvent().locals.session, role: 'streamer' as const, sid: 'test', iat: 0, expires_at: 0, ...identity };
  const context = (target: string, extra: Record<string, unknown> = {}) => expect.objectContaining({
    broadcaster_user_id: target, actor_id: '7', impersonator_id: identity.impersonator_id, ...extra
  });
  await setTermsConsent(session, { source: 'consent', locale: 'en', requestId: UUID });
  await setMarketing(session, { status: 'withdrawn', locale: 'en' });
  await setSessionReplay(session, true);
  expect(calls).toEqual([
    [consentSet, context(terms)],
    [marketingSet, context(settings, { delegate_of: identity.delegate_of, source: 'settings' })],
    [replaySet, context(settings, { delegate_of: identity.delegate_of, session_replay: true })]
  ]);
});

type TermsCase = {
  name: string;
  fields?: Record<string, string>;
  next?: string;
  status: number;
  location?: string;
  write?: boolean;
  session?: Record<string, string> | null;
  refused?: boolean;
  onboarded?: boolean;
  active?: boolean;
};

const termsCases: TermsCase[] = [
  { name: 'accepted terms continue to the next pending page', next: '/commands?tab=1', status: 303, location: '/consent?next=%2Fcommands%3Ftab%3D1', write: true },
  { name: 'a posted marketing choice is ignored', fields: { marketing: 'yes' }, status: 303, location: '/consent?next=%2F', write: true },
  { name: 'active owner finishes onboarding', onboarded: false, active: true, status: 303, location: '/consent?next=%2F', write: true },
  { name: 'inactive owner finishes onboarding', onboarded: false, active: false, status: 303, location: '/consent?next=%2F', write: true },
  { name: 'untrusted source and actor', fields: { source: 'welcome', actor_id: '8' }, status: 303, location: '/consent?next=%2F', write: true },
  { name: 'unchecked terms', fields: { consent: '' }, status: 400 },
  { name: 'missing request ID', fields: { request_id: '' }, status: 400 },
  { name: 'stale displayed version', fields: { terms_version: '2025-01' }, status: 400 },
  { name: 'signed out', session: null, status: 401 },
  { name: 'delegate accepts for their own account', session: { user_id: '7', delegate_of: '8' }, status: 303, location: '/consent?next=%2F', write: true },
  { name: 'impersonation', session: { user_id: '7', impersonator_id: '9' }, status: 403 },
  { name: 'off-site return', next: '//example.test/settings', status: 303, location: '/consent?next=%2F', write: true },
  { name: 'self return', next: '/consent/?next=/settings', status: 303, location: '/consent?next=%2F', write: true },
  { name: 'refused terms write does not onboard', refused: true, onboarded: false, active: true, status: 502, write: true }
];

function onboardingCalls(row: TermsCase): { writes: [string, unknown][]; events: Parameters<typeof published>[] } {
  const onboarding = row.onboarded === false && !row.refused;
  return {
    writes: onboarding ? [[onboardedSet, { broadcaster_user_id: '7', onboarded: true }]] : [],
    events: onboarding && row.active ? [[SUB.outgress, { type: 'eventsub', broadcaster_id: '7', payload: { enabled: true } }, { flush: true }]] : []
  };
}

async function submit(action: 'terms' | 'marketing' | 'replay', event: unknown) {
  return Promise.resolve().then(() => actions[action](event as never)).catch((err) => err);
}

test.each(termsCases)('terms action: $name', async (row) => {
  const event = actionEvent({ ...acceptance, ...row.fields });
  const value = { onboarded: row.onboarded ?? true, active: row.active, marketingStatus: 'none' };
  const locals = { ...event.locals, session: row.session === undefined ? event.locals.session : row.session, accountState: { value } };
  reply = { ok: !row.refused };
  const result = await submit('terms', { ...event, locals, url: reader(row.next ?? '/') });
  const payload = {
    broadcaster_user_id: '7', actor_id: '7', delegate_of: undefined, impersonator_id: undefined,
    terms_version: TERMS_VERSION, source: 'consent', locale: 'fr', request_id: UUID
  };
  const { writes, events } = onboardingCalls(row);
  expect(result).toMatchObject(row.location ? { status: row.status, location: row.location } : { status: row.status });
  expect({ calls, published: published.mock.calls }).toEqual({
    calls: row.write ? [[consentSet, payload], ...writes] : [], published: events
  });
});

const owner = { broadcaster_user_id: '7', actor_id: '7', delegate_of: undefined, impersonator_id: undefined };

test.each([
  { name: 'yes to product emails grants', action: 'marketing', answer: 'yes', status: 303, write: [marketingSet, { ...owner, status: 'granted', locale: 'en', source: 'consent' }] },
  { name: 'no to product emails stores the decline', action: 'marketing', answer: 'no', status: 303, write: [marketingSet, { ...owner, status: 'withdrawn', locale: 'en', source: 'consent' }] },
  { name: 'emails already granted are not rewritten', action: 'marketing', answer: 'no', state: { marketingStatus: 'granted' }, status: 303 },
  { name: 'emails already declined are not rewritten', action: 'marketing', answer: 'yes', state: { marketingStatus: 'withdrawn' }, status: 303 },
  { name: 'emails are not offered without a mailing address', action: 'marketing', answer: 'yes', address: '', status: 303 },
  { name: 'emails are not written without a reachable address', action: 'marketing', answer: 'yes', state: { marketingReachable: false }, status: 303 },
  { name: 'analytics accepted', action: 'replay', answer: 'yes', status: 303, write: [replaySet, { ...owner, session_replay: true }] },
  { name: 'analytics declined', action: 'replay', answer: 'no', status: 303, write: [replaySet, { ...owner, session_replay: false }] },
  { name: 'an answer before the terms is refused', action: 'replay', answer: 'yes', state: { termsVersion: '' , onboarded: false }, status: 400 },
  { name: 'a delegate cannot answer', action: 'marketing', answer: 'yes', session: { delegate_of: '8' }, status: 403 },
  { name: 'view-as cannot answer', action: 'replay', answer: 'yes', session: { impersonator_id: '9' }, status: 403 }
] as const)('consent answer: $name', async (row) => {
  if ('address' in row) privateEnv.BUSINESS_MAILING_ADDRESS = row.address || undefined;
  const event = actionEvent({ answer: row.answer });
  const value = { ...answered, marketingStatus: 'none', sessionReplay: null, ...('state' in row ? row.state : {}) };
  const session = { ...event.locals.session, ...('session' in row ? row.session : {}) };
  const result = await submit(row.action, { ...event, locals: { ...event.locals, session, accountState: { value } }, url: reader('/commands') });
  const location = row.status === 303 ? '/consent?next=%2Fcommands' : undefined;
  const writes: unknown[] = 'write' in row && row.write ? [row.write] : [];
  expect({ status: result.status, location: result.location, calls: calls as unknown[] }).toEqual({ status: row.status, location, calls: writes });
});

test.each([
  { name: 'active new owner', status: 303, want: [stateGet, consentSet, SUB.outgress, onboardedSet] },
  { name: 'already onboarded owner', onboarded: true, status: 303, want: [stateGet, consentSet] },
  { name: 'state read still fails', failure: stateGet, status: 502, want: [stateGet] },
  { name: 'EventSub cannot be published', failure: SUB.outgress, status: 502, want: [stateGet, consentSet, SUB.outgress] },
  { name: 'onboarding write fails', failure: onboardedSet, status: 502, want: [stateGet, consentSet, SUB.outgress, onboardedSet] }
])('terms submission with unreadable request state: $name', async ({ onboarded, failure, status, want }) => {
  stateReply = { active: true, onboarded: onboarded ?? false };
  failedSubject = failure;
  const result = await submit('terms', { ...actionEvent(acceptance), url: reader('/') });
  expect({ status: result.status, operations }).toEqual({ status, operations: [...want] });
});

test.each([
  { name: 'outdated terms with everything unanswered show the terms first', state: { termsVersion: '2026-10', marketingStatus: 'none', sessionReplay: null }, screen: 'terms' },
  { name: 'unset product emails show only the emails page', state: { marketingStatus: 'none' }, screen: 'emails' },
  { name: 'unset emails then analytics', state: { marketingStatus: 'none', sessionReplay: null }, screen: 'emails' },
  { name: 'unset emails are not asked without a mailing address', state: { marketingStatus: 'none', sessionReplay: null }, address: '', screen: 'improve' },
  { name: 'no contact email or address key hides the emails page', state: { marketingStatus: 'none', marketingReachable: false, sessionReplay: null }, screen: 'improve' },
  { name: 'no contact email and analytics answered asks nothing', state: { marketingStatus: 'none', marketingReachable: false }, landing: '/settings' },
  { name: 'granted emails hide the emails page', state: { marketingStatus: 'granted', sessionReplay: null }, screen: 'improve' },
  { name: 'declined emails hide the emails page', state: { marketingStatus: 'withdrawn', sessionReplay: null }, screen: 'improve' },
  { name: 'unanswered analytics alone', state: { sessionReplay: null }, screen: 'improve' },
  { name: 'everything answered', state: {}, landing: '/settings' },
  { name: 'declined analytics is not asked again', state: { sessionReplay: false, marketingStatus: 'withdrawn' }, landing: '/settings' },
  { name: 'onboarded owner with legacy acceptance', state: { termsVersion: '' }, landing: '/settings' },
  { name: 'delegate with outdated terms accepts their own terms', session: { delegate_of: '8' }, state: { termsVersion: '' , onboarded: false }, screen: 'terms' },
  { name: 'delegate is never asked about emails or analytics', session: { delegate_of: '8' }, state: { marketingStatus: 'none', sessionReplay: null }, landing: '/settings' },
  { name: 'view-as is never asked', session: { impersonator_id: '9' }, state: { termsVersion: '' }, landing: '/' }
])('consent load: $name', async (row) => {
  if (row.address !== undefined) privateEnv.BUSINESS_MAILING_ADDRESS = row.address || undefined;
  const locals = { session: { user_id: '7', ...row.session }, locale: 'en', accountState: { value: { ...answered, ...row.state } } };
  const result = await Promise.resolve().then(() => load({ locals, url: reader('/settings') } as never)).catch((err) => err);
  const got = row.landing ? { landing: result.location } : { screen: result.screen, terms: result.consent !== null, address: result.mailingAddress };
  const want = row.landing ? { landing: row.landing } : { screen: row.screen, terms: row.screen === 'terms', address: row.screen === 'emails' ? mailingAddress : '' };
  expect({ got, calls }).toEqual({ got: want, calls: [] });
});

test('signed out visitors sign in first', async () => {
  const result = await Promise.resolve().then(() => load({ locals: { locale: 'en' }, url: reader('/commands') } as never)).catch((err) => err);
  expect(result.location).toBe('/login?next=%2Fconsent%3Fnext%3D%252Fcommands');
});
