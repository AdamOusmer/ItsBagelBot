// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, mock, test } from 'bun:test';
import { stubSvelteKit } from '../../../../test/sveltekit';

stubSvelteKit();

const saveApp = mock(async (_id: string, _secret: string): Promise<{ ok: boolean; error?: string }> => ({ ok: true }));
const store = await import('#lib/server/spotify-store');
mock.module('#lib/server/spotify-store', () => ({ ...store, spotifyStore: () => ({ saveApp }) }));

const { actions } = await import('./+page.server');

function save(id: string, secret: string) {
  const body = new URLSearchParams({ client_id: id, client_secret: secret });
  return actions.saveApp({
    request: new Request('https://dashboard.test/songqueue?/saveApp', { method: 'POST', body }),
    locals: { session: { user_id: '42' }, locale: 'de' }
  } as never);
}

const id = '0123456789ABCdef';
const secret = 's'.repeat(16);

test.each([
  ['', '', 'client_id', 'Kopiere den Wert für „Client-ID“ aus den Einstellungen deiner Spotify-App.'],
  [id, '   ', 'client_secret', 'Kopiere den Wert für „Client-Secret“ aus den Einstellungen deiner Spotify-App.'],
  [id, 'short', 'client_secret', '„Client-Secret“ muss 16 bis 128 Zeichen lang sein. Kopiere den ganzen Wert.'],
  ['Client ID: ' + id, secret, 'client_id', 'Verwende für „Client-ID“ nur A-Z, a-z und 0-9. Entferne Leer- und Sonderzeichen.'],
  [id, 'a'.repeat(129), 'client_secret', '„Client-Secret“ muss 16 bis 128 Zeichen lang sein. Kopiere den ganzen Wert.']
])('Spotify keys reject invalid input before writing %#', async (value, password, field, error) => {
  saveApp.mockClear();
  const result = await save(value, password);
  expect(result).toMatchObject({ status: 400, data: { ok: false, field, error } });
  expect(saveApp).not.toHaveBeenCalled();
});

test('Spotify keys trim surrounding whitespace and accept both length limits', async () => {
  const long = secret.repeat(8);
  saveApp.mockClear();
  expect(await save(' ' + id, long + '\n')).toEqual({ ok: true });
  expect(saveApp.mock.calls).toEqual([[id, long]]);
});

test('Spotify app storage errors keep the keys out of the response', async () => {
  saveApp.mockResolvedValueOnce({ ok: false, error: 'refused ' + secret });
  const result = await save(id, secret);
  expect(result).toMatchObject({
    status: 502,
    data: { ok: false, error: 'Wir konnten die Spotify-Schlüssel nicht speichern. Versuche es gleich noch einmal.' }
  });
  expect(JSON.stringify(result)).not.toContain(secret);
});
