// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { env } from '@bagel/kit/server/env';
import type { ReplayConfig } from '#lib/session-replay';
import { isSelfSignIn } from './owner';

const OPT_IN_COUNTRIES: ReadonlySet<string> = new Set([
  'AT', 'BE', 'BG', 'HR', 'CY', 'CZ', 'DK', 'EE', 'FI', 'FR', 'DE', 'GR', 'HU', 'IE', 'IT', 'LV', 'LT', 'LU', 'MT',
  'NL', 'PL', 'PT', 'RO', 'SK', 'SI', 'ES', 'SE', 'IS', 'LI', 'NO', 'GB', 'CH', 'CA', 'XX', 'T1'
]);
const COUNTRY_CODE = /^[A-Z][A-Z1]$/;

function consentRequired(request: Request): boolean {
  const country = request.headers.get('cf-ipcountry')?.toUpperCase() ?? '';
  if (!COUNTRY_CODE.test(country)) return true;
  return OPT_IN_COUNTRIES.has(country);
}

function browserApp() {
  const app = {
    accountID: env.NR_ACCOUNT_ID ?? '',
    applicationID: env.NR_BROWSER_APPLICATION_ID ?? '',
    licenseKey: env.NR_BROWSER_LICENSE_KEY ?? ''
  };
  return Object.values(app).every(Boolean) ? app : null;
}

export function sessionReplay(locals: App.Locals, request: Request): ReplayConfig | null {
  const app = browserApp();
  if (!app || !isSelfSignIn(locals.session)) return null;
  return { ...app, consentRequired: consentRequired(request) };
}
