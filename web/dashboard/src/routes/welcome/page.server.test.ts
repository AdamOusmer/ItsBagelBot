// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { beforeEach, expect, mock, test } from 'bun:test';
import { TERMS_VERSION } from '@bagel/kit/consent';
import { privateEnv, stubSvelteKit } from '../../../test/sveltekit';
import { actionEvent, captureAnalytics } from '../../../test/analytics';

stubSvelteKit();
let saveFails = false;
let consentFails = false;
let publishFails = false;
let spotifyFails = false;
const writes: unknown[] = [];
const mailingAddress = 'test mailing address';
const requestId = '11111111-2222-4333-8444-555555555555';
const acceptedForm = { consent: 'yes', terms_version: TERMS_VERSION, request_id: requestId };
const services = await import('../../lib/server/services');
mock.module('#lib/server/services', () => ({
  ...services,
  setTermsConsent: async (...args: unknown[]) => {
    if (consentFails) throw new Error('consent failed');
    writes.push(['consent', ...args]);
    return { ok: true };
  },
  setMarketing: async (_session: unknown, choice: unknown) => {
    writes.push(['marketing', choice]);
  },
  setOnboarded: async (...args: unknown[]) => {
    if (saveFails) throw new Error('save failed');
    writes.push(['onboarded', ...args]);
  },
  publishEventSub: async (...args: unknown[]) => {
    writes.push(['eventsub', ...args]);
    if (publishFails) throw new Error('publish failed');
  },
  setSessionReplay: async (_session: unknown, on: boolean) => {
    writes.push(['replay', on]);
  }
}));
mock.module('#lib/server/feature-presets', () => ({
  applyFeaturePreset: async (...args: unknown[]) => {
    writes.push(['preset', ...args]);
  }
}));
mock.module('#lib/server/spotify-store', () => ({
  spotifyStore: () => ({
    grant: async () => {
      if (spotifyFails) throw new Error('spotify store down');
      return { connected: true, scopes: [], needsReconnect: false };
    },
    app: async () => ({ present: true, clientId: 'abc' })
  })
}));
const commandsStore = await import('../../lib/server/commands-store');
mock.module('#lib/server/commands-store', () => ({
  ...commandsStore,
  listModulesForEditing: async () => [{ name: 'valorant', is_enabled: true, revision: 4 }],
  patchModule: async (p: unknown) => {
    writes.push(['link', p]);
    return { rev: 5, conflict: false, synced: true };
  }
}));
const { actions, load } = await import('./+page.server');
const recorded = captureAnalytics();
const welcomeEvent = (query = '') => ({ ...actionEvent(), url: new URL(`https://dashboard.test/welcome${query}`) });
beforeEach(() => {
  saveFails = false;
  consentFails = false;
  publishFails = false;
  spotifyFails = false;
  privateEnv.BUSINESS_MAILING_ADDRESS = mailingAddress;
  writes.length = 0;
});

test.each([
  { name: 'a readable Spotify store reports the grant', fails: false, connected: true },
  { name: 'an unreadable Spotify store still loads onboarding', fails: true, connected: false }
])('welcome Spotify state: $name', async ({ fails, connected }) => {
  spotifyFails = fails;
  const data = (await load(welcomeEvent() as never)) as { spotify: { connected: boolean } };
  expect(data.spotify.connected).toBe(connected);
});

test('counts the welcome view once', async () => {
  await load(welcomeEvent() as never);
  expect(await recorded()).toEqual([['onboarding.steps|viewed', 1]]);
});

test.each([
  { name: 'owner with unreadable state still gets a consent form', session: {}, accountState: undefined, want: { landing: null, terms: true } },
  { name: 'unaccepted owner gets a terms form', session: {}, accountState: { value: { onboarded: false } }, want: { landing: null, terms: true } },
  { name: 'onboarded owner with legacy terms', session: {}, accountState: { value: { onboarded: true, termsVersion: '' } }, want: { landing: null, terms: false } },
  { name: 'accepted owner', session: {}, accountState: { value: { onboarded: true, termsVersion: TERMS_VERSION } }, want: { landing: null, terms: false } },
  { name: 'unaccepted delegate', session: { delegate_of: '2' }, accountState: { value: { onboarded: false } }, want: { landing: '/', terms: false } },
  { name: 'accepted delegate', session: { delegate_of: '2' }, accountState: { value: { onboarded: true } }, want: { landing: '/', terms: false } },
  { name: 'impersonation', session: { impersonator_id: '3' }, accountState: { value: { onboarded: false } }, want: { landing: '/', terms: false } }
])('load for $name', async ({ session, accountState, want }) => {
  const event = welcomeEvent() as { locals: Record<string, unknown> & { session: Record<string, unknown> } };
  Object.assign(event.locals.session, session);
  event.locals.accountState = accountState;
  const got = await Promise.resolve(load(event as never)).then(
    (data) => ({ landing: null, terms: (data as { consent: unknown }).consent !== null }),
    (e: { location?: string }) => ({ landing: e.location ?? null, terms: false })
  );
  expect(got).toEqual(want);
});

test.each([
  { name: 'active account', active: true, published: [['eventsub', '7', true, { flush: true }]] },
  { name: 'disabled account', active: false, published: [] },
  { name: 'posted marketing and analytics choices are ignored', active: false, published: [], form: { marketing: 'yes', answer: 'yes' } }
])('accepting the terms on welcome: $name', async ({ active, published, form }) => {
  const event = actionEvent({ ...acceptedForm, locale: 'fr', ...form });
  const locals = { ...event.locals, accountState: { value: { onboarded: false, active, marketingStatus: 'none' } } };
  const result = await actions.consent({ ...event, locals } as never);
  expect(result).toEqual({ ok: true });
  expect(writes).toEqual([
    ['consent', locals.session, { source: 'welcome', locale: 'fr', requestId }],
    ...published,
    ['onboarded', '7', true]
  ]);
});

test.each([
  { action: 'consent', accepted: false, status: 400, counts: [['onboarding.steps|consent_missing', 1]] },
  { action: 'consent', accepted: true, consentFailed: true, status: 502, counts: [['onboarding.steps|save_failed', 1]] },
  { action: 'consent', accepted: true, failed: true, status: 502, counts: [['onboarding.steps|save_failed', 1]] },
  { action: 'consent', accepted: true, status: undefined, counts: [] },
  { action: 'consent', accepted: true, status: 403, counts: [], session: { delegate_of: '2' } },
  { action: 'consent', accepted: true, status: 403, counts: [], session: { impersonator_id: '3' } },
  { action: 'done', accepted: false, status: 400, counts: [['onboarding.steps|consent_missing', 1]] },
  { action: 'finishImport', accepted: false, status: 400, counts: [['onboarding.steps|consent_missing', 1]] },
  { action: 'done', accepted: true, failed: true, status: 502, counts: [['onboarding.steps|save_failed', 1]] },
  { action: 'finishImport', accepted: true, failed: true, status: 502, counts: [['onboarding.steps|save_failed', 1]] },
  { action: 'done', accepted: true, status: 303, counts: [['onboarding.preset|quiet', 1]] },
  { action: 'finishImport', accepted: true, status: undefined, counts: [['onboarding.preset|import', 1]] }
])('$action accepted=$accepted failed=$failed session=$session', async (row) => {
  saveFails = row.failed ?? false;
  consentFails = row.consentFailed ?? false;
  const event = actionEvent({ ...acceptedForm, consent: row.accepted ? 'yes' : '', preset: 'quiet' });
  Object.assign(event.locals, {
    session: { ...event.locals.session, ...row.session },
    accountState: { value: { termsVersion: row.accepted ? TERMS_VERSION : '' } }
  });
  const response = await Promise.resolve().then(() => actions[row.action](event as never)).catch((err) => err);
  expect({ status: response.status, counts: await recorded() }).toEqual({
    status: row.status, counts: row.counts.map(([field, n]) => [field, n])
  });
  if (row.status === 403 || row.consentFailed) expect(writes).toEqual([]);
});

test.each([
  { action: 'done', fails: false, status: 303, writes: [['preset', '7', 'quiet', []], ['eventsub', '7', true, { flush: true }], ['onboarded', '7', true]] },
  { action: 'finishImport', fails: true, status: 502, writes: [['eventsub', '7', true, { flush: true }]] }
])('welcome $action resumes active onboarding with saved terms', async (row) => {
  publishFails = row.fails;
  const event = actionEvent({ preset: 'quiet' });
  const locals = { ...event.locals, accountState: { value: { active: true, onboarded: false, termsVersion: TERMS_VERSION } } };
  const response = await Promise.resolve().then(() => actions[row.action]({ ...event, locals } as never)).catch((err) => err);
  expect({ status: response.status, writes }).toEqual({ status: row.status, writes: [...row.writes] });
});

type SetupRow = { name: string; action: string; form: Record<string, string>; want: unknown; writes: unknown[]; terms?: string; marketing?: string };

test.each<SetupRow>([
  { name: 'analytics before the terms is refused', action: 'replay', form: { answer: 'yes' }, want: { status: 400 }, writes: [], terms: '' },
  { name: 'analytics accepted', action: 'replay', form: { answer: 'yes' }, want: { ok: true, replay: { accountID: '100', applicationID: '200', licenseKey: 'NRJS-key' } }, writes: [['replay', true]] },
  { name: 'analytics declined', action: 'replay', form: { answer: 'no' }, want: { ok: true, replay: null }, writes: [['replay', false]] },
  { name: 'product emails accepted', action: 'marketing', form: { answer: 'yes' }, want: { ok: true }, writes: [['marketing', { status: 'granted', locale: 'en', source: 'welcome' }]] },
  { name: 'product emails declined are stored', action: 'marketing', form: { answer: 'no' }, want: { ok: true }, writes: [['marketing', { status: 'withdrawn', locale: 'en', source: 'welcome' }]] },
  { name: 'product emails already answered are not rewritten', action: 'marketing', form: { answer: 'yes' }, want: { ok: true }, writes: [], marketing: 'withdrawn' },
  { name: 'a Riot ID is linked', action: 'link', form: { feature: 'valorant', account: ' Frosty#EUW1 ', platform: 'console' }, want: { ok: true }, writes: [['link', { userId: '7', name: 'valorant', isEnabled: true, partial: { account: 'Frosty#EUW1', platform: 'console' }, expectedRev: 4 }]] },
  { name: 'an unknown Valorant ladder is refused', action: 'link', form: { feature: 'valorant', account: 'Frosty#EUW1', platform: 'switch' }, want: { status: 400 }, writes: [] },
  { name: 'an unknown feature is refused', action: 'link', form: { feature: 'fortnite', account: 'Ninja' }, want: { status: 400 }, writes: [] },
  { name: 'a blank account is refused', action: 'link', form: { feature: 'valorant', account: '  ' }, want: { status: 400 }, writes: [] },
  { name: 'finishing keeps picked features on', action: 'done', form: { preset: 'quiet', feature: 'mcsr' }, want: { status: 303 }, writes: [['preset', '7', 'quiet', ['mcsr']], ['onboarded', '7', true]] }
])('welcome setup step: $name', async ({ action, form, want, writes: expected, terms, marketing }) => {
  Object.assign(privateEnv, { NR_ACCOUNT_ID: '100', NR_BROWSER_APPLICATION_ID: '200', NR_BROWSER_LICENSE_KEY: 'NRJS-key' });
  const event = actionEvent(form);
  const value = { onboarded: false, termsVersion: terms ?? TERMS_VERSION, marketingStatus: marketing ?? 'none', marketingReachable: true };
  const locals = { ...event.locals, accountState: { value } };
  const result = await Promise.resolve().then(() => actions[action]({ ...event, locals } as never)).catch((err) => err);
  const got = result && 'status' in result ? { status: result.status } : result;
  expect({ got, writes }).toEqual({ got: want, writes: expected });
});

test.each([
  { name: 'everything unanswered', state: { marketingStatus: 'none', sessionReplay: null }, want: { askEmails: true, askReplay: true } },
  { name: 'emails unset without a mailing address', state: { marketingStatus: 'none', sessionReplay: null }, address: '', want: { askEmails: false, askReplay: true } },
  { name: 'emails unset without a contact email', state: { marketingStatus: 'none', marketingReachable: false, sessionReplay: null }, want: { askEmails: false, askReplay: true } },
  { name: 'emails granted', state: { marketingStatus: 'granted', sessionReplay: false }, want: { askEmails: false, askReplay: false } },
  { name: 'emails declined and analytics accepted', state: { marketingStatus: 'withdrawn', sessionReplay: true }, want: { askEmails: false, askReplay: false } }
])('welcome consent pages when $name', async ({ state, address, want }) => {
  privateEnv.BUSINESS_MAILING_ADDRESS = address ?? mailingAddress;
  const event = welcomeEvent();
  const locals = { ...event.locals, accountState: { value: { onboarded: false, termsVersion: '', marketingReachable: true, ...state } } };
  const { askEmails, askReplay } = (await load({ ...event, locals } as never)) as { askEmails: boolean; askReplay: boolean };
  expect({ askEmails, askReplay }).toEqual(want);
});
