// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

const fields = ['client_id', 'client_secret'] as const;

export type CredentialField = (typeof fields)[number];

function issue(value: string) {
  if (!value) return 'spotify.app.keyMissing';
  if (/[^A-Za-z0-9]/.test(value)) return 'spotify.app.keyCharacters';
  if (value.length < 16 || value.length > 128) return 'spotify.app.keyLength';
}

export function credentialProblem(data: FormData) {
  for (const field of fields) {
    const key = issue(String(data.get(field) ?? '').trim());
    if (key) return { field, key } as const;
  }
}
