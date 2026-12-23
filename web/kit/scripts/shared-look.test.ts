// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { resolve } from 'node:path';

const styles = resolve(import.meta.dir, '../styles');
const rootTokens = /(?:^|[\s,}]):root\s*\{[^}]*--bb-/;

test('kit sheets leave the global look to the ui tokens every site already loads', async () => {
  const owners: string[] = [];
  for await (const sheet of new Bun.Glob('*.css').scan({ cwd: styles })) {
    if (rootTokens.test(await Bun.file(resolve(styles, sheet)).text())) owners.push(sheet);
  }
  expect(owners, 'move these values to ui/styles/brand.css or ui/styles/semantic.css').toEqual([]);
});
