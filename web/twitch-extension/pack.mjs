// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { execFileSync } from 'node:child_process';
import { cpSync, mkdirSync, rmSync, statSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = dirname(fileURLToPath(import.meta.url));
const assets = resolve(root, '../../overlays/assets');
const borrowed = {
  'nobody.webp': 'pets/act-bagel.webp',
  'fonts/AnnaLuz-Cut.woff2': 'AnnaLuz-Cut.woff2',
  'fonts/dm-sans-latin.woff2': 'dm-sans-latin.woff2',
};

export function pack(out) {
  rmSync(out, { recursive: true, force: true });
  cpSync(join(root, 'src'), out, { recursive: true });
  mkdirSync(join(out, 'fonts'));
  Object.entries(borrowed).forEach(([name, asset]) => cpSync(join(assets, asset), join(out, name)));
}

function main() {
  const out = join(root, 'dist');
  const zip = join(root, 'stream-pet.zip');
  pack(out);
  rmSync(zip, { force: true });
  execFileSync('zip', ['-qrX', zip, '.', '-x', '.DS_Store'], { cwd: out });
  console.log(`stream-pet.zip ${(statSync(zip).size / 1024).toFixed(0)} KB`);
}

if (process.argv[1] === fileURLToPath(import.meta.url)) main();
