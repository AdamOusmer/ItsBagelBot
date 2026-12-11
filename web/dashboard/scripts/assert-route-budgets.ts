// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { gzipSync } from 'node:zlib';
process.env.NEW_RELIC_ENABLED ??= 'false';


const OUTPUT = fileURLToPath(new URL('../.svelte-kit/output/', import.meta.url));
const IMMUTABLE = '_app/immutable/';

interface Budget {
  js: number;
  css: number;
  catalog: number;
  lazy: number;
}

// Initial-load gzip bytes per route. catalog is the largest non-English locale's slices for the route's initial
// chunks; lazy is the same for every slice the route can import later. A raise needs the measurement and the
// reason in the same commit.
const BUDGETS: Record<string, Budget> = {
  // css raised from 21900 (2026-10-29) for the aurora footer in the shared stylesheet (+413 B): measured 21873, ~2% room.
  // css raised from 22300 (2026-10-31) for the halo orb pulse layer that keeps the blur off the per-frame path:
  // measured 22319 (CI 22318), ~2% room.
  // js raised from 97700 (2026-10-31) for the bb-fit element with content-visibility parking and the WAAPI off-stage
  // pause in the shared ui lib: measured 98318, ~0.5% room.
  // js raised from 98800 (2026-11-02) for the public reading progress bar: measured 98358 before and 98903 after
  // (+545 B) on macOS, ~2% room.
  // css raised from 22800 (2026-11-03) for the shared avatar plate stylesheet (aurora circle behind small bolotas):
  // CI measured 22849, ~2% room.
  // js raised from 100900 (2026-11-08): shared cursor pointer sampling changed the shell bundle;
  // CI measured 100926 B gzip after integration, ~0.3% room.
  // js raised from 101200 (2026-11-21): the cursor ring snaps to its target while a button is held (slider drag);
  // CI measured 101217 B gzip, ~0.1% room.
  // js raised from 101300 (2026-11-22) for the shared play and stop glyphs in ui/lib/icons.ts (voice preview):
  // measured 101324 B gzip on macOS, ~0.4% room.
  // js raised from 101700 (2026-11-24): merging main plus the alpha account field moves shared shell code, measured 102007 B
  // gzip on macOS, ~0.2% room.
  // js raised from 102100 (2026-12-10): the song overlay route adds ~3 B to the route table and shared shell code
  // drifted since 2026-11-24; CI measured 102153 B gzip (macOS 102159), ~0.2% room.
  '/(public)/login': { js: 102400, css: 23300, catalog: 2900, lazy: 0 },
  // js raised from 118700 (2026-10-29) for the shared Glide rail selector (+128 B): measured 118765, ~2% room.
  // css raised from 44700 (2026-10-29) for the aurora footer in the shared stylesheet (+413 B): measured 44682, ~1% room.
  // css raised from 45200 (2026-10-29) for the shared .bb-prose style in typography.css (+213 B gzip there): CI measured 45295, ~1% room.
  // js raised from 121000 (2026-10-31) for the bb-fit element with content-visibility parking and the WAAPI off-stage
  // pause in the shared ui lib: measured 121030, ~0.4% room.
  // js and css raised from 121500 / 45700 (2026-11-03) for the shared AvatarPlate block and its stylesheet: CI measured
  // 121501 / 45712, ~0.4% / ~1% room.
  // js raised from 122000 (2026-11-04): shipping the Recipes pages moves shared code into the shell, main 121861 to 122132, ~0.4% room.
  // js and css raised from 122600 / 46200 (2026-11-07) for the account menu inside the shared Rail and the optional fold:
  // measured 123085 / 46202 on macOS, ~1% / ~1.5% room.
  // js and catalog raised from 124300 / 5000 (2026-11-21) for the integrated delegated/admin topbar context in the shared
  // Topbar and its locale copy: measured 125128 / 5065 B gzip on macOS, ~0.5% / ~2.5% room.
  // js raised from 125800 (2026-12-11): opt-in analytics loads from the shared layout on every page, measured 125856 B
  // gzip on macOS, ~0.4% room.
  '/(app)': { js: 126400, css: 46900, catalog: 5200, lazy: 0 },
  // js raised from 138900 (2026-10-29): main already measured 138945, Glide adds 131 B for 139076, ~2% room.
  // css raised from 46000 (2026-10-29): main measured 45607, the aurora footer adds 413 B for 46020, ~1% room.
  // css raised from 46500 (2026-10-29) for the shared .bb-prose style in typography.css: CI measured 46697, ~1% room.
  // js raised from 142000 (2026-11-04) for the rehearsed chat line row shared with the Recipes builder preview: main
  // measured 141937, this change 142123 (+186 B) on macOS, ~2% room for CI's larger linux gzip.
  // css raised from 47200 (2026-11-07) for the shared Rail fold and account menu styles: measured 47604 on macOS, ~1.5% room.
  // js raised from 145000 (2026-11-08): the shared cursor shell change measured 145040 B gzip
  // on this route in CI after integration, ~0.25% room.
  // js raised from 145400 (2026-11-21): the module command toggles (#1935) plus the bb-collapse create hint and lines
  // cap measured 145445 B gzip in CI, ~0.25% room.
  // js raised from 145800 (2026-11-21) for the Premium mark and lock on the !tts built-in row: measured 146697 B gzip
  // on macOS after integration, ~0.5% room for CI's larger linux gzip.
  // js and css raised from 147400 / 48300 (2026-11-21) for the integrated delegated/admin topbar context in the shared
  // Topbar and shell.css: measured 148060 / 48403 B gzip on macOS, ~0.5% / ~1% room.
  // js raised from 148800 (2026-11-23) for the shared shell immersive mode (AppShell, ConsoleShell, layout) and the picker
  // panel bottom placement that the alpha overlay editor needs: measured 148854 B gzip on macOS against about 148760 on
  // main alone. No alpha route code reaches this route.
  // js raised from 148900 (2026-11-24): merging main plus the alpha account field moves shared shell code, measured 149041 B
  // gzip on macOS, ~0.2% room.
  // js raised from 149200 (2026-12-11): opt-in analytics in the shared layout plus main, measured 149451 B gzip on macOS,
  // ~0.2% room.
  // js raised from 149800 (2026-12-10) for the Discord glyph back in the shared icon map for the contact page: main
  // measured 149447, this change 149861 (+414 B) on macOS, ~0.4% room.
  '/(app)/commands': { js: 150500, css: 48900, catalog: 4600, lazy: 31200 },
  // js and css raised from 100000 / 21500 (2026-10-29) for the aurora footer: CI measured main at 99484 / 21152 and
  // this change at 100323 / 21571 (+839 / +419 B), ~1-2% room.
  // css raised from 22000 (2026-10-30) for the leaderboard-style title and orbs: measured 22146 B, ~1.6% room.
  // js and css raised from 101500 / 22500 (2026-11-02) for the public reading progress bar: measured 101025 / 22271
  // before and 101572 / 22597 after (+547 / +326 B) on macOS, ~2% room for CI's larger linux gzip.
  // js raised from 103600 (2026-11-08): the compact support card brings the shared animated Bolota
  // renderer onto the commands page for the first time. CI measured 111599 B gzip; ~2% room.
  // css raised from 23050 (2026-11-17) for the strong alert look in the shared alert stylesheet: measured 23090 on
  // macOS, ~2% room.
  '/(public)/user/[channel]': { js: 114000, css: 23550, catalog: 2800, lazy: 0 }
};

interface RouteEntry {
  nodes: number[];
}

function readText(path: string): string {
  return readFileSync(join(OUTPUT, path), 'utf8');
}

function gzipSize(path: string): number {
  return gzipSync(readFileSync(join(OUTPUT, 'client', path)), { level: 9 }).length;
}

function sum(paths: Iterable<string>): number {
  let total = 0;
  for (const path of paths) total += gzipSize(path);
  return total;
}

function parseRoutes(): Map<string, RouteEntry> {
  const manifest = readText('server/manifest-full.js');
  const nodeBlock = /nodes: \[([\s\S]*?)\n\t\t\],/.exec(manifest)?.[1] ?? '';
  const nodeFiles = [...nodeBlock.matchAll(/nodes\/(\d+)\.js/g)].map((match) => Number(match[1]));
  const routes = new Map<string, RouteEntry>();
  const pattern = /id: "([^"]+)",\s*pattern: [^,]+,\s*params: [^\n]*\n\s*page: \{ layouts: \[([^\]]*)\], errors: \[[^\]]*\], leaf: (\d+) \}/g;
  for (const match of manifest.matchAll(pattern)) {
    const layouts = match[2].split(',').map((slot) => slot.trim()).filter((slot) => /^\d+$/.test(slot));
    routes.set(match[1], { nodes: [...layouts.map(Number), Number(match[3])].map((slot) => nodeFiles[slot] ?? slot) });
  }
  if (routes.size === 0) throw new Error('route budgets: no routes found in server/manifest-full.js');
  return routes;
}

async function nodeAssets(node: number): Promise<{ imports: string[]; stylesheets: string[] }> {
  const module = await import(join(OUTPUT, `server/nodes/${node}.js`));
  return { imports: module.imports ?? [], stylesheets: module.stylesheets ?? [] };
}

function entryFiles(): string[] {
  return readdirSync(join(OUTPUT, 'client', IMMUTABLE, 'entry'))
    .filter((name) => /^(start|app)\.[^.]+\.js$/.test(name))
    .map((name) => `${IMMUTABLE}entry/${name}`);
}

function sliceLocales(): string[] {
  return readdirSync(join(OUTPUT, 'client', IMMUTABLE, 'i18n'), { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => entry.name);
}

const chunkName = (file: string): string => file.slice(file.lastIndexOf('/') + 1).replace(/\.js$/, '');

const slicedChunks = new Set<string>(JSON.parse(readText('client/_app/i18n-slices.json')));

function sliceFiles(js: Iterable<string>, locale: string): string[] {
  return [...js].filter((file) => slicedChunks.has(chunkName(file))).map((file) => `${IMMUTABLE}i18n/${locale}/${chunkName(file)}.json`);
}

function largestLocale(js: Iterable<string>): number {
  return Math.max(...sliceLocales().map((locale) => sum(sliceFiles(js, locale))));
}

interface ManifestChunk {
  file: string;
  imports?: string[];
  dynamicImports?: string[];
}

const manifest: Record<string, ManifestChunk> = JSON.parse(readText('client/.vite/manifest.json'));
const byFile = new Map(Object.values(manifest).map((chunk) => [chunk.file, chunk]));

function staticClosure(keys: readonly string[], out = new Set<string>()): Set<string> {
  for (const key of keys.filter((candidate) => manifest[candidate] && !out.has(manifest[candidate].file))) {
    out.add(manifest[key].file);
    staticClosure(manifest[key].imports ?? [], out);
  }
  return out;
}

/** Chunks a route can load after its first render through dynamic imports, other route nodes excluded. */
function lazyFiles(initial: ReadonlySet<string>): Set<string> {
  const dynamic = [...initial].flatMap((file) => byFile.get(file)?.dynamicImports ?? []).filter((key) => !key.includes('/nodes/'));
  return new Set([...staticClosure(dynamic)].filter((file) => !initial.has(file)));
}

async function measure(route: RouteEntry): Promise<Budget> {
  const js = new Set(entryFiles());
  const css = new Set<string>();
  for (const node of route.nodes) {
    const assets = await nodeAssets(node);
    assets.imports.forEach((file) => js.add(file));
    assets.stylesheets.forEach((file) => css.add(file));
  }
  return { js: sum(js), css: sum(css), catalog: largestLocale(js), lazy: largestLocale(lazyFiles(js)) };
}

const routes = parseRoutes();
let failed = false;
for (const [routeId, budget] of Object.entries(BUDGETS)) {
  const route = routes.get(routeId);
  if (!route) throw new Error(`route budgets: ${routeId} is not a route`);
  const actual = await measure(route);
  for (const key of ['js', 'css', 'catalog', 'lazy'] as const) {
    const ok = actual[key] <= budget[key];
    failed ||= !ok;
    console.log(`${ok ? 'ok' : 'FAIL'} ${routeId} ${key}: ${actual[key]} B gzip (budget ${budget[key]})`);
  }
}
if (failed) process.exit(1);
