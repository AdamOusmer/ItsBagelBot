// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { listedFields } from '../inertia/form-body';

function bodyOf(entries: [string, string | File][]): FormData {
  const body = new FormData();
  for (const [name, value] of entries) body.append(name, value);
  return body;
}

test('repeated names are sent as a list and single names keep their name', () => {
  const sent = listedFields(bodyOf([['player', '42'], ['spot', '1'], ['player', '43'], ['tag[]', 'a'], ['tag[]', 'b']]));
  expect([...sent.entries()]).toEqual([['player[]', '42'], ['player[]', '43'], ['spot', '1'], ['tag[]', 'a'], ['tag[]', 'b']]);
});

test('an uploaded file keeps its name next to a list', () => {
  const sent = listedFields(bodyOf([['file', new File(['{}'], 'recipes.json')], ['index', '0'], ['index', '2']]));
  expect(sent.getAll('index[]')).toEqual(['0', '2']);
  expect((sent.get('file') as File).name).toBe('recipes.json');
});
