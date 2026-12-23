// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { plugin } from 'bun';
import { readFileSync } from 'node:fs';
import { compile, compileModule } from 'svelte/compiler';

const typescript = new Bun.Transpiler({ loader: 'ts' });

plugin({
  name: 'svelte-ssr',
  setup(build) {
    build.onLoad({ filter: /\.svelte\.ts$/ }, ({ path }) => {
      const source = typescript.transformSync(readFileSync(path, 'utf8'));
      return { contents: compileModule(source, { generate: 'server', filename: path }).js.code, loader: 'js' };
    });
    build.onLoad({ filter: /\.svelte$/ }, ({ path }) => {
      const { js } = compile(readFileSync(path, 'utf8'), { generate: 'server', filename: path });
      return { contents: js.code, loader: 'ts' };
    });
  },
});

plugin({
  name: 'css-stub',
  setup(build) {
    build.onLoad({ filter: /\.css$/ }, () => ({ contents: '', loader: 'js' }));
  },
});
