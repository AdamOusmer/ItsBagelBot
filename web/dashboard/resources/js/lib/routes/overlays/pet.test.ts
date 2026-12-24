// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { petActs, petAnimals, petColors, petNameLimit, petSwitches } from './pet.ts';

const repo = new URL('../../../../../../../', import.meta.url);
const read = (path: string) => JSON.parse(readFileSync(new URL(path, repo), 'utf8'));

test('pet settings match the table the service validates against', () => {
  const { fields } = read('internal/domain/overlays/testdata/widget-settings.json').kinds.pet;
  assert.deepEqual(fields, [
    { key: 'animal', type: 'select', options: [...petAnimals] },
    { key: 'color', type: 'select', options: [...petColors] },
    { key: 'name', type: 'text', limit: petNameLimit },
    ...petSwitches.map(key => ({ key, type: 'boolean' }))
  ]);
});

type Item = { id: string; act: object; label?: Record<string, string> };

test('the preview offers every act and snack of the menu under the same name', () => {
  const { touch, acts, snacks }: { touch: Item; acts: Item[]; snacks: Item[] } = read('overlays/pet-menu.json');
  assert.deepEqual(petActs.play, Object.fromEntries([touch, ...acts].map(({ id, act }) => [id, act])));
  assert.deepEqual(Object.entries(petActs.bits).map(([name, { snack }]) => [name, snack]), snacks.map(({ id }) => [id, id]));
  for (const { id, label = {} } of [...acts, ...snacks]) {
    const shown = Object.keys(label).map(lang => [lang, read(`locales/${lang}/console/overlays/pet.json`).acts[id]]);
    assert.deepEqual(Object.fromEntries(shown), label);
  }
});
