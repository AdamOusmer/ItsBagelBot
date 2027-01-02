// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { join } from 'node:path';

const here = import.meta.dir;
const outDir = join(here, '../../../overlays');
const targets = { 'base/paint.js': 'paint-entry.ts', 'kinds/chatbox/renderer.js': 'entry.ts' } as const;
const banner = '/* Copyright (c) 2026 Adam Ousmer. All rights reserved. Proprietary. No license granted. See LICENSE.md. */';

async function bundle(entry: string): Promise<string> {
  const result = await Bun.build({
    entrypoints: [join(here, entry)],
    target: 'browser',
    format: 'iife',
    banner
  });
  if (!result.success) throw new Error(result.logs.join('\n'));
  const source = await result.outputs[0]!.text();
  return source.replace(/^\s*\/\/ .*$/gm, '').replaceAll('/* @__PURE__ */ ', '').trimEnd() + '\n';
}

if (import.meta.main) {
  for (const [name, entry] of Object.entries(targets)) await Bun.write(join(outDir, name), await bundle(entry));
}
