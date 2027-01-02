// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { join } from 'node:path';
import { dependencies } from './package.json';

const here = import.meta.dir;
export const target = join(here, '../../overlays/assets/pets/show.min.js');

export async function banner(): Promise<string> {
  const hash = new Bun.CryptoHasher('sha256');
  const files = [...new Bun.Glob('src/**/*.js').scanSync(here)].sort();
  for (const file of files) hash.update(file).update(await Bun.file(join(here, file)).text());
  return [
    '/* Copyright (c) 2026 Adam Ousmer. All rights reserved. Proprietary. No license granted. See LICENSE.md.',
    `   Built from web/pets, source ${hash.digest('hex')}.`,
    `   Includes three.js ${dependencies.three}, MIT License, see three.LICENSE. */`
  ].join('\n');
}

async function bundle(): Promise<string> {
  const result = await Bun.build({
    entrypoints: [join(here, 'src/show.js')],
    target: 'browser',
    format: 'esm',
    minify: true
  });
  if (!result.success) throw new Error(result.logs.join('\n'));
  return `${await banner()}\n${await result.outputs[0]!.text()}`;
}

if (import.meta.main) await Bun.write(target, await bundle());
