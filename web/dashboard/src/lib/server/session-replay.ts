// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { env } from '@bagel/kit/server/env';
import type { ReplayConfig } from '#lib/session-replay';
import { currentAccount, needsTerms } from './consent';
import { isSelfSignIn } from './owner';

export function replayApp(): ReplayConfig | null {
  const app = {
    accountID: env.NR_ACCOUNT_ID ?? '',
    applicationID: env.NR_BROWSER_APPLICATION_ID ?? '',
    licenseKey: env.NR_BROWSER_LICENSE_KEY ?? ''
  };
  return Object.values(app).every(Boolean) ? app : null;
}

function choseReplay(locals: App.Locals): boolean {
  const account = currentAccount(locals);
  return account?.sessionReplay === true && !needsTerms(account);
}

export function sessionReplay(locals: App.Locals): ReplayConfig | null {
  if (!isSelfSignIn(locals.session) || !choseReplay(locals)) return null;
  return replayApp();
}
