// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { randomUUID } from 'node:crypto';
import { fail } from '@sveltejs/kit';
import { TERMS_VERSION } from '@bagel/kit/consent';
import { isLocale, translate, type Locale } from '@bagel/kit/i18n';
import { env } from '@bagel/kit/server/env';
import { logger } from '@bagel/kit/server/logger';
import { actionError } from './action-errors';
import { isSelfSignIn } from './owner';
import { freshAccountState, publishEventSub, setMarketing, setOnboarded, setSessionReplay, setTermsConsent, type AccountState } from '#lib/server/services';
import type { Session } from './session';

const REQUEST_ID = /^[\da-f]{8}-(?:[\da-f]{4}-){3}[\da-f]{12}$/i;
type ConsentSource = 'consent' | 'welcome';
type TermsSubmission = { source: ConsentSource; requestId: string };
type FormEvent = { locals: App.Locals; request: Request };

export function currentAccount(locals: App.Locals) {
  const state = locals.accountState;
  return state && 'value' in state ? state.value : null;
}

type TermsState = Pick<AccountState, 'termsVersion' | 'onboarded'>;
type ConsentState = TermsState & Partial<Pick<AccountState, 'sessionReplay' | 'marketingStatus' | 'marketingReachable'>>;
type Account = ConsentState | null | undefined;
type MaybeSession = Session | null | undefined;

export function needsTerms(account: TermsState | null | undefined): boolean {
  const version = account?.termsVersion ?? '';
  if (version === '' && account?.onboarded) return false;
  return version < TERMS_VERSION;
}

export function businessMailingAddress(): string {
  return env.BUSINESS_MAILING_ADDRESS?.trim() ?? '';
}

function marketingAskable(account: Account): boolean {
  return account?.marketingStatus === 'none' && account.marketingReachable === true;
}

export function needsMarketingChoice(account: Account, session: MaybeSession): boolean {
  return marketingAskable(account) && isSelfSignIn(session) && !!businessMailingAddress();
}

export function needsReplayChoice(account: Account, session: MaybeSession): boolean {
  return isSelfSignIn(session) && account?.sessionReplay === null;
}

export function needsConsent(account: Account, session: MaybeSession): boolean {
  return needsTerms(account) || needsMarketingChoice(account, session) || needsReplayChoice(account, session);
}

export function consentFields() {
  return { requestId: randomUUID() };
}

function upstreamFailed(err: unknown, op: string, locale: Locale) {
  logger.error({ err }, `[consent] ${op} failed`);
  return fail(502, { error: translate(locale, 'consent.saveError') });
}

async function answer({ locals, request }: FormEvent, op: string, write: (session: Session, yes: boolean) => Promise<unknown>) {
  const { session, locale } = locals;
  if (needsTerms(currentAccount(locals))) return fail(400, { error: translate(locale, 'onboarding.consentHint') });
  if (!isSelfSignIn(session)) return fail(403, { error: actionError(locale, 'Not allowed.') });
  const yes = (await request.formData()).get('answer') === 'yes';
  try {
    await write(session, yes);
  } catch (err) {
    return upstreamFailed(err, op, locale);
  }
  return { yes };
}

export function submitReplay(event: FormEvent) {
  return answer(event, 'session_replay_set', (session, yes) => setSessionReplay(session, yes));
}

export function submitMarketing(event: FormEvent, source: ConsentSource) {
  const { locals } = event;
  const asked = needsMarketingChoice(currentAccount(locals), locals.session);
  return answer(event, 'marketing_set', async (session, yes) => {
    if (asked) await setMarketing(session, { status: yes ? 'granted' : 'withdrawn', locale: locals.locale, source });
  });
}

function termsRequestId(form: FormData): string | null {
  const id = form.get('request_id');
  if (form.get('terms_version') !== TERMS_VERSION) return null;
  return typeof id === 'string' && REQUEST_ID.test(id) ? id : null;
}

function mayAccept(session: Session, source: ConsentSource): boolean {
  return source === 'welcome' ? isSelfSignIn(session) : !session.impersonator_id;
}

async function persistTerms(locals: App.Locals, session: Session, form: FormData, terms: TermsSubmission) {
  const uid = session.user_id;
  const formLocale = form.get('locale');
  const locale = isLocale(formLocale) ? formLocale : locals.locale;
  let op = 'state_get';
  try {
    const account = currentAccount(locals) ?? await freshAccountState(uid);
    op = 'consent_set';
    await setTermsConsent(session, { ...terms, locale });
    const setup = terms.source === 'welcome' || !account.onboarded;
    if (setup && account.active) {
      op = 'eventsub publish';
      await publishEventSub(uid, true, { flush: true });
    }
    if (setup) {
      op = 'onboarded_set';
      await setOnboarded(uid, true);
    }
    return { uid };
  } catch (err) {
    return upstreamFailed(err, op, locale);
  }
}

export async function submitTerms({ locals, request }: FormEvent, source: ConsentSource) {
  const { session, locale } = locals;
  if (!session) return fail(401, { error: actionError(locale, 'Not signed in.') });
  if (!mayAccept(session, source)) return fail(403, { error: actionError(locale, 'Not allowed.') });

  const form = await request.formData();
  const requestId = termsRequestId(form);
  if (form.get('consent') !== 'yes') return fail(400, { error: translate(locale, 'onboarding.consentHint') });
  if (!requestId) return fail(400, { error: translate(locale, 'consent.reload') });
  return persistTerms(locals, session, form, { source, requestId });
}
