// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

// Keep this side-effect import: without it ARM and Intel images build different client bundles.
import '../sorted-readdir.mjs';
import inertia from '@inertiajs/vite';
import { svelte, vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import laravel from 'laravel-vite-plugin';
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vite';
import { bundledUiSheets } from '../kit/scripts/bundled-ui-sheets.mjs';
import { i18nCatalogs } from '../kit/scripts/i18n-catalogs.ts';
import { localeChunks } from '../kit/scripts/locale-chunks.mjs';

const shim = (file: string) => fileURLToPath(new URL(`../kit/inertia/${file}`, import.meta.url));
const ui = (dir: string) => fileURLToPath(new URL(`../../ui/${dir}`, import.meta.url));

export default defineConfig({
  plugins: [
    laravel({ input: ['resources/js/app.ts'], refresh: false, detectTls: false }),
    inertia({ ssr: false }),
    svelte({ preprocess: vitePreprocess() }),
    i18nCatalogs(),
    bundledUiSheets()
  ],
  resolve: {
    alias: {
      '@bagel/ui/styles': ui('styles'),
      '@bagel/ui/fonts': ui('fonts'),
      '$app/env': shim('env.ts'),
      '$app/state': shim('state.svelte.ts'),
      '$app/navigation': shim('navigation.ts'),
      '$app/forms': shim('forms.ts')
    },
    dedupe: ['@bagel/ui', 'svelte', '@inertiajs/core', '@inertiajs/svelte', '@luzir/bolota', 'lenis', '@paper-design/shaders']
  },
  // Widening fs.allow to '..' or '../..' serves sibling apps or the whole repo over /@fs in dev.
  server: { host: 'localhost', port: 5175, fs: { allow: ['.', '../kit', '../../ui', '../../locales'] } },
  // Named exports give every lazily imported locale file a namespace object: +40% gzip on the fr catalog.
  json: { namedExports: false },
  build: {
    minify: 'terser',
    sourcemap: false,
    // Without this group each locales/<code>/console file ships as its own chunk and request.
    rolldownOptions: { output: { codeSplitting: { groups: [localeChunks] } } }
  }
});
