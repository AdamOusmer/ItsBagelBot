// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { readdirSync } from 'node:fs';
import { artifacts } from '../scripts/gen-go-fixtures';
import { CASES, GENERATED_TEMPLATES, PARTIAL_TEMPLATES } from './go-twin.cases';

const TEMPLATES = new URL('../templates/', import.meta.url);
const HINT = 'run `bun run gen:go-fixtures` in ui and commit the result';

const listed = (dir: string, suffix: string): string[] =>
  readdirSync(new URL(dir, TEMPLATES))
    .filter((file) => file.endsWith(suffix))
    .map((file) => file.slice(0, -suffix.length))
    .sort();

test('committed Go twin artifacts equal a fresh Svelte render', async () => {
  const stale: string[] = [];
  for (const [path, expected] of artifacts()) {
    const committed = await Bun.file(new URL(path, TEMPLATES)).text().catch(() => null);
    if (committed !== expected) stale.push(path);
  }
  expect(stale, HINT).toEqual([]);
});

test('every case template has a Go view and no fixture is orphaned', () => {
  const views = new Set(listed('views/', '.html'));
  const missing = CASES.map((kase) => kase.template).filter((template) => !views.has(template));
  const expected = CASES.flatMap((kase) => [`${kase.name}.html`, `${kase.name}.props.json`]).sort();
  const onDisk = readdirSync(new URL('testdata/', TEMPLATES)).sort();
  expect({ missing, onDisk }).toEqual({ missing: [], onDisk: expected });
});

test('every Go view has a parity case, is generated, or is a covered partial', () => {
  const covered = new Set([...CASES.map((kase) => kase.template), ...GENERATED_TEMPLATES, ...PARTIAL_TEMPLATES]);
  expect(listed('views/', '.html').filter((view) => !covered.has(view))).toEqual([]);
});
