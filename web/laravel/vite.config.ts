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

export default defineConfig({
  define: { 'import.meta.env.VITE_BUILD_VERSION': JSON.stringify(process.env.BUILD_VERSION || 'dev') },
  plugins: [
    laravel({ input: ['resources/js/app.ts', 'resources/js/public.ts', 'resources/js/service-worker.ts'], refresh: false, detectTls: false }),
    inertia({ ssr: false }),
    svelte({ preprocess: vitePreprocess(), compilerOptions: { discloseVersion: false } }),
    i18nCatalogs({ exclude: ['admin'] }),
    bundledUiSheets()
  ],
  resolve: {
    alias: {
      '$app/env': shim('env.ts'),
      '$app/state': shim('state.svelte.ts'),
      '$app/navigation': shim('navigation.ts'),
      '$app/forms': shim('forms.ts')
    },
    // @bagel/ui installs its own copy; without this the footer ships a second bolota engine.
    dedupe: ['@luzir/bolota']
  },
  // Widening fs.allow to '..' or '../..' serves sibling apps or the whole repo over /@fs in dev.
  server: { host: 'localhost', port: 5173, fs: { allow: ['.', '../kit', '../../ui', '../../locales'] } },
  // Named exports give every lazily imported locale file a namespace object: +40% gzip on the fr catalog.
  json: { namedExports: false },
  build: {
    minify: 'terser',
    sourcemap: false,
    // Inertia treats an unnamed function as no component; inlined layouts lose their names without keep_fnames.
    terserOptions: { ecma: 2020, module: true, toplevel: true, compress: { passes: 2, ecma: 2020, keep_fnames: true } },
    // Without this group each locales/<code>/console file ships as its own chunk and request.
    rolldownOptions: { output: { codeSplitting: { groups: [localeChunks] } } }
  }
});
