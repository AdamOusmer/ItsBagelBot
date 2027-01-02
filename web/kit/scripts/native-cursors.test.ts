// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { resolve } from 'node:path';

const root = resolve(import.meta.dir, '../../..');
const sources = new Bun.Glob('{ui,web}/**/*.{astro,css,html,js,mjs,svelte,ts,templ}');
const generated = /\/(?:node_modules|dist|build|\.astro|coverage|\.svelte-kit)\//;
const replacement = /\bcursor\s*[:=]\s*['"]?\s*(?:none\b|url\s*\()|(?:bb|bagel)-cursor|cursor-engine|custom[_-]?cursor|CursorSwitch|Cursor\.svelte/i;

test('sites and shared UI keep native browser cursors', async () => {
  const violations: string[] = [];
  for await (const path of sources.scan({ cwd: root })) {
    if (generated.test(path) || path.endsWith('.test.ts')) continue;
    const source = await Bun.file(resolve(root, path)).text();
    if (replacement.test(source)) violations.push(path);
  }
  expect(violations).toEqual([]);
});
