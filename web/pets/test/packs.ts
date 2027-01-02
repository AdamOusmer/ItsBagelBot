// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { join } from 'node:path';
import { openPack } from '../src/pack.js';

const folder = join(import.meta.dir, '../../../overlays/assets/pets');

export function pack(name: string) {
  return openPack(new Response(Bun.file(join(folder, `${name}.pet`))));
}
