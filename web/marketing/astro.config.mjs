// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

// @ts-check
import { defineConfig } from 'astro/config';
import sitemap from '@astrojs/sitemap';
import { existsSync, readFileSync } from 'node:fs';
import { surfaceLocales } from '@bagel/kit/i18n/fs';

const locales = surfaceLocales('website');
const defaultLocale = 'en';
const guideDir = new URL('./src/content/guides/', import.meta.url);

/** @param {string} url */
function hasGuideBody(url) {
  const match = new URL(url).pathname.match(/^\/(?:([^/]+)\/)?guides\/(?:([^/]+)\/)?$/);
  if (!match) return true;
  const [, lang = defaultLocale, slug = 'hub'] = match;
  if (lang === defaultLocale || !locales.includes(lang)) return true;
  if (!existsSync(new URL(`${slug}.${defaultLocale}.ts`, guideDir)) && slug !== 'hub') return true;
  return existsSync(new URL(`${slug}.${lang}.json`, guideDir));
}

const distDir = new URL('./dist/', import.meta.url);

/** @param {string} url */
function declaredModified(url) {
  const page = new URL(`.${new URL(url).pathname}index.html`, distDir);
  if (!existsSync(page)) return undefined;
  return readFileSync(page, 'utf8').match(/"dateModified":"(\d{4}-\d{2}-\d{2})"/)?.[1];
}

export default defineConfig({
  site: 'https://itsbagelbot.com',
  // src/script/prefetch.ts owns prefetching: the edge answers 503 to <link rel="prefetch">.
  prefetch: false,
  compressHTML: true,
  integrations: [
    sitemap({
      filter: (page) => !/\/changelog\/v[^/]+\/$/.test(page) && hasGuideBody(page),
      i18n: {
        defaultLocale,
        locales: Object.fromEntries(locales.map((l) => [l, l])),
      },
      serialize(item) {
        const dated = { ...item, lastmod: declaredModified(item.url) };
        const links = item.links?.filter((l) => hasGuideBody(l.url));
        const fallback = links?.find((l) => l.lang === defaultLocale);
        if (!links || !fallback) return dated;
        return { ...dated, links: [...links, { lang: 'x-default', url: fallback.url }] };
      },
    }),
  ],

  i18n: {
    defaultLocale,
    locales,
    routing: {
      prefixDefaultLocale: false,
      redirectToDefaultLocale: false,
    },
  },

  server: {
    host: true,
  },

  vite: {
    server: {
      allowedHosts: true,
      fs: { allow: ['..', '../../ui/fonts', '../../ui/assets'] },
    },
    // @bagel/ui installs its own copy; without this the footer ships a second bolota engine.
    resolve: {
      dedupe: ['@luzir/bolota'],
    },
    build: {
      // Keep application scripts external for ClientRouter's execution ordering.
      assetsInlineLimit: 0,
    },
  },

  build: {
      inlineStylesheets: 'always',
  },

  markdown: {
      // Legal copy must render byte-for-byte: no typographic substitution.
      smartypants: false,
  },

});
