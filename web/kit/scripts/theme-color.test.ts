// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { resolve } from 'node:path';

const root = resolve(import.meta.dir, '../..');
const brand = await Bun.file(resolve(root, '../ui/styles/brand.css')).text();
const charcoal = brand.match(/--bb-black:\s*(#[0-9a-f]{6});/i)?.[1];

for (const [site, layout] of [
  ['dashboard', 'resources/views/app.html'],
  ['marketing', 'src/layouts/Layout.astro'],
  ['docs', 'src/layouts/Base.astro']
]) {
  test(`${site} browser and install colors match the shared surface`, async () => {
    const manifest = await Bun.file(resolve(root, site, 'public/site.webmanifest')).json();
    const source = await Bun.file(resolve(root, site, layout)).text();
    expect(manifest).toMatchObject({ theme_color: charcoal, background_color: charcoal });
    expect(source).toContain(`name="theme-color" content="${charcoal}"`);
  });
}

test('admin browser color matches the shared surface', async () => {
  const source = await Bun.file(resolve(root, 'admin/resources/views/app.html')).text();
  expect(source).toContain(`name="theme-color" content="${charcoal}"`);
});

test('offline fallback matches the dashboard surface without external styles', async () => {
  const offline = await Bun.file(resolve(root, 'dashboard/public/offline.html')).text();
  expect(offline).toContain(`name="theme-color" content="${charcoal}"`);
  expect(offline).toContain(`${charcoal};`);
});

test('server-rendered public pages use the shared browser color', async () => {
  const head = await Bun.file(resolve(root, 'console/kit/head.go')).text();
  expect(head).toContain(`Color: "${charcoal}"`);
});
