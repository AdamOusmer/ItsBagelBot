// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { translate, type Locale } from '@bagel/kit/i18n';

const fields = ['client_id', 'client_secret'] as const;
export type CredentialField = (typeof fields)[number];

function issue(value: string, field: CredentialField, locale: Locale) {
  const params = { field: translate(locale, field === 'client_id' ? 'spotify.app.clientIdLabel' : 'spotify.app.clientSecretLabel') };
  if (!value) return translate(locale, 'spotify.app.keyMissing', params);
  if (/[^A-Za-z0-9]/.test(value)) return translate(locale, 'spotify.app.keyCharacters', params);
  if (value.length < 16 || value.length > 128) return translate(locale, 'spotify.app.keyLength', params);
}

export function credentialProblem(data: FormData, locale: Locale) {
  for (const field of fields) {
    const error = issue(String(data.get(field) ?? '').trim(), field, locale);
    if (error) return { field, error };
  }
}
