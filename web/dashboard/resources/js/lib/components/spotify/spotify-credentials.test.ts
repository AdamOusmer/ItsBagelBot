// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { credentialProblem } from './spotify-credentials.ts';

const fixtures = new URL('../../../../../handlers/songqueue/testdata/credentials.json', import.meta.url);

for (const { name, id, secret, field, key } of JSON.parse(readFileSync(fixtures, 'utf8'))) {
  test(`Spotify keys: ${name}`, () => {
    const data = new FormData();
    data.set('client_id', id);
    data.set('client_secret', secret);
    assert.deepEqual(credentialProblem(data), field ? { field, key } : undefined);
  });
}
