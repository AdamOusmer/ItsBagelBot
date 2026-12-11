// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { redirect } from '@sveltejs/kit';
import {
  businessMailingAddress,
  consentFields,
  currentAccount,
  needsMarketingChoice,
  needsReplayChoice,
  needsTerms,
  submitMarketing,
  submitReplay,
  submitTerms
} from '#lib/server/consent';
import { consentPath, loginPath, returnTo } from '#lib/server/consent-route';
import type { Session } from '#lib/server/session';
import type { Actions, PageServerLoad, RequestEvent } from './$types';

type Screen = 'terms' | 'emails' | 'improve';

function pendingScreen(locals: App.Locals, session: Session): Screen | null {
  const account = currentAccount(locals);
  if (needsTerms(account)) return 'terms';
  if (needsMarketingChoice(account, session)) return 'emails';
  return needsReplayChoice(account, session) ? 'improve' : null;
}

export const load: PageServerLoad = async ({ locals, url }) => {
  const session = locals.session;
  const next = returnTo(url);
  if (!session) throw redirect(302, loginPath(next));
  if (session.impersonator_id) throw redirect(303, '/');
  const screen = pendingScreen(locals, session);
  if (!screen) throw redirect(303, next);
  return { ...screenData(screen), next };
};

function screenData(screen: Screen) {
  return {
    screen,
    consent: screen === 'terms' ? consentFields() : null,
    mailingAddress: screen === 'emails' ? businessMailingAddress() : ''
  };
}

function continueFrom(event: RequestEvent): never {
  throw redirect(303, consentPath(returnTo(event.url)));
}

export const actions: Actions = {
  terms: async (event) => {
    const saved = await submitTerms(event, 'consent');
    return 'uid' in saved ? continueFrom(event) : saved;
  },
  marketing: async (event) => {
    const saved = await submitMarketing(event, 'consent');
    return 'yes' in saved ? continueFrom(event) : saved;
  },
  replay: async (event) => {
    const saved = await submitReplay(event);
    return 'yes' in saved ? continueFrom(event) : saved;
  }
};
