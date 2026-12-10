// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { fail, redirect, type Cookies } from '@sveltejs/kit';
import { publishEventSub, setOnboarded } from '#lib/server/services';
import {
  consentFields,
  currentAccount,
  needsMarketingChoice,
  needsReplayChoice,
  needsTerms,
  submitMarketing,
  submitReplay,
  submitTerms
} from '#lib/server/consent';
import { applyFeaturePreset } from '#lib/server/feature-presets';
import { count } from '@bagel/kit/server/analytics';
import { SERVER_STRATEGIES } from '#lib/server/importer';
import { actionError } from '#lib/server/action-errors';
import { hasOwnerAccess, isSelfSignIn } from '#lib/server/owner';
import { replayApp, sessionReplay } from '#lib/server/session-replay';
import type { Session } from '#lib/server/session';
import { patchModuleConfig } from '#lib/server/commands-store';
import { attachLinkedUUID } from '#lib/server/minecraft-uuid';
import { spotifyConfigured, spotifyRedirectURI } from '#lib/server/oauth';
import { spotifyReturnFlags } from '#lib/server/spotify-oauth';
import { spotifyStore } from '#lib/server/spotify-store';
import { LINK_FIELDS, isLinkFeature, isSetupFeature } from '#lib/onboarding-features';
import { IMPORT_SOURCES, moduleDef, type ImportSource } from '@bagel/kit';
import { translate, type Locale } from '@bagel/kit/i18n';
import type { Actions, PageServerLoad } from './$types';

const SETUP_PRESETS = new Set(['start-new', 'integrate', 'quiet']);
const ACCOUNT_MAX = 64;
type SetupPreset = 'start-new' | 'integrate' | 'quiet';
type Counted = SetupPreset | 'import';

function termsAccepted(locals: App.Locals): boolean {
  return !needsTerms(currentAccount(locals));
}

function sourceConnected(id: ImportSource, cookies: Cookies): boolean {
  const check = SERVER_STRATEGIES[id].connected;
  if (!check) return false;
  return check(cookies);
}

function connectedSources(cookies: Cookies): Record<ImportSource, boolean> {
  return Object.fromEntries(IMPORT_SOURCES.map((id) => [id, sourceConnected(id, cookies)])) as Record<
    ImportSource,
    boolean
  >;
}

function owner(locals: App.Locals) {
  const s = locals.session;
  if (!s) return { failure: fail(401, { error: actionError(locals.locale, 'Sign in to finish setup.') }) };
  if (!hasOwnerAccess(s)) return { failure: fail(403, { error: actionError(locals.locale, 'Only the channel owner can finish setup.') }) };
  return { uid: s.user_id };
}

async function finishOnboarding(locals: App.Locals, uid: Session['user_id']) {
  const account = currentAccount(locals);
  const pendingEnrollment = account?.active && !account.onboarded;
  if (pendingEnrollment) await publishEventSub(uid, true, { flush: true });
  await setOnboarded(uid, true);
}

async function markOnboarded(save: () => Promise<unknown>, locale: Locale) {
  try {
    await save();
    return null;
  } catch {
    count('onboarding.steps', 'save_failed');
    return fail(502, { error: translate(locale, 'onboarding.saveError') });
  }
}

async function persist(locals: App.Locals, counted: Counted, save: (uid: string) => Promise<unknown>) {
  const who = owner(locals);
  if ('failure' in who) return who.failure;
  const failed = await markOnboarded(() => save(who.uid), locals.locale);
  if (failed) return failed;
  count('onboarding.preset', counted);
  return null;
}

async function finishSetup<R>(
  locals: App.Locals,
  counted: Counted,
  save: (uid: string) => Promise<unknown>,
  finish: () => R
) {
  const failed = await persist(locals, counted, save);
  if (failed) return failed;
  return finish();
}

function recordConsentFailure<T extends { status: number }>(failure: T): T {
  if (failure.status === 400) count('onboarding.steps', 'consent_missing');
  if (failure.status === 502) count('onboarding.steps', 'save_failed');
  return failure;
}

async function spotifySetup(uid: string, url: URL) {
  const store = spotifyStore(uid);
  const [grant, app] = await Promise.all([store.grant(), store.app()]);
  const { errorSlug, connectWarning } = spotifyReturnFlags(url);
  const redirectUri = spotifyConfigured() ? spotifyRedirectURI() : '';
  return {
    connected: grant.connected,
    app,
    redirectUri,
    errorSlug: errorSlug || (redirectUri ? '' : 'unconfigured'),
    connectWarning
  };
}

function linkRequest(form: FormData) {
  const feature = form.get('feature');
  if (!isLinkFeature(feature)) return null;
  const partial = Object.fromEntries(LINK_FIELDS[feature].map((key) => [key, String(form.get(key) ?? '').trim()]));
  const def = moduleDef(feature);
  return def && accountValid(partial.account) ? { def, partial } : null;
}

const accountValid = (account: string) => account.length > 0 && account.length <= ACCOUNT_MAX;

export const load: PageServerLoad = async ({ locals, cookies, url }) => {
  const s = locals.session;
  if (!s) throw redirect(302, `/login?next=${encodeURIComponent('/welcome')}`);
  if (!isSelfSignIn(s)) throw redirect(303, '/');
  const accepted = termsAccepted(locals);
  count('onboarding.steps', 'viewed');
  return {
    name: s.display_name || s.login,
    login: s.login,
    connected: connectedSources(cookies),
    accepted,
    consent: accepted ? null : consentFields(),
    askEmails: needsMarketingChoice(currentAccount(locals), s),
    askReplay: needsReplayChoice(currentAccount(locals), s),
    replay: sessionReplay(locals),
    spotify: await spotifySetup(s.user_id, url)
  };
};

export const actions: Actions = {
  consent: async ({ locals, request }) => {
    const result = await submitTerms({ locals, request }, 'welcome');
    if (!('uid' in result)) return recordConsentFailure(result);
    return { ok: true };
  },
  marketing: async (event) => {
    const result = await submitMarketing(event, 'welcome');
    return 'yes' in result ? { ok: true } : result;
  },
  done: async ({ locals, request }) => {
    if (!termsAccepted(locals)) return consentMissing(locals);
    const form = await request.formData();
    const value = form.get('preset');
    if (typeof value !== 'string' || !SETUP_PRESETS.has(value)) {
      return fail(400, { error: actionError(locals.locale, 'Choose a setup.') });
    }
    const preset = value as SetupPreset;
    const picked = form.getAll('feature').filter(isSetupFeature);
    return finishSetup(
      locals,
      preset,
      async (uid) => {
        await applyFeaturePreset(uid, preset, picked);
        await finishOnboarding(locals, uid);
      },
      () => {
        throw redirect(303, '/');
      }
    );
  },
  replay: async (event) => {
    const result = await submitReplay(event);
    if (!('yes' in result)) return result;
    return { ok: true, replay: result.yes ? replayApp() : null };
  },
  link: async ({ locals, request }) => {
    if (!termsAccepted(locals)) return consentMissing(locals);
    const who = owner(locals);
    if ('failure' in who) return who.failure;
    const link = linkRequest(await request.formData());
    if (!link) return fail(400, { error: actionError(locals.locale, 'Invalid input.') });
    const partial = await attachLinkedUUID(link.def, link.partial, locals);
    await patchModuleConfig({ userId: who.uid, name: link.def.id, partial });
    return { ok: true };
  },
  finishImport: async ({ locals }) => {
    if (!termsAccepted(locals)) return consentMissing(locals);
    return finishSetup(locals, 'import', (uid) => finishOnboarding(locals, uid), () => ({ ok: true }));
  }
};

function consentMissing(locals: App.Locals) {
  count('onboarding.steps', 'consent_missing');
  return fail(400, { error: actionError(locals.locale, 'Accept the agreement.') });
}
