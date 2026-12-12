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

const shared = {
  test: /\/(?:ui\/(?:svelte|lib)|web\/kit|resources\/js\/lib)\//,
  minShareCount: 3,
  includeDependenciesRecursively: false
};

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
      '@bagel/ui/styles': ui('styles'),
      '@bagel/ui/fonts': ui('fonts'),
      '$app/env': shim('env.ts'),
      '$app/state': shim('state.svelte.ts'),
      '$app/navigation': shim('navigation.ts'),
      '$app/forms': shim('forms.ts')
    },
    dedupe: ['@bagel/ui', 'svelte', '@inertiajs/core', '@inertiajs/svelte', '@luzir/bolota', 'lenis', 'motion', '@paper-design/shaders']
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
    rolldownOptions: {
      output: {
        codeSplitting: {
          groups: [
            localeChunks,
            { ...shared, name: 'ui-common', test: /\/ui\/lib\//, tags: ['$initial'] },
            { name: 'public-common', test: /\/resources\/js\/public\//, entriesAware: true },
            { ...shared, name: 'console-shell', tags: ['$initial'] },
            { ...shared, name: 'console-shared' }
          ]
        }
      }
    }
  }
});
