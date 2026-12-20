#!/usr/bin/env bun
// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { parts } from '../../web/node_modules/@luzir/bolota/dist/index.js';

const root = resolve(import.meta.dir, '../..');
const target = join(root, 'deploy/k8s/config/error-pages.html');
const ui = (path: string) => readFileSync(join(root, 'ui', path), 'utf8');

const MASCOT = { name: 'oven_fresh', size: 240 };

const FONTS = ['AnnaLuz-Cut.woff2', 'dm-sans-latin.woff2', 'dm-mono-400.woff2'];

type Group = { name: string; codes: number[]; action: 'home' | 'signIn' | 'retry' };

// Order matters: the first group whose codes match wins, and the two catch-alls go last.
const GROUPS: Group[] = [
  { name: 'notFound', codes: [404, 410], action: 'home' },
  { name: 'access', codes: [401, 403], action: 'signIn' },
  { name: 'rateLimited', codes: [429], action: 'retry' },
  { name: 'unavailable', codes: [502, 503, 504], action: 'retry' },
  { name: 'server', codes: [], action: 'retry' },
  { name: 'unexpected', codes: [], action: 'retry' },
];

const ACTIONS = {
  home: { key: 'backToDashboard', href: '/' },
  signIn: { key: 'signIn', href: '/login' },
  retry: { key: 'tryAgain', href: '' },
};

const FIELDS = ['Eyebrow', 'Title', 'Description'];
const SHARED = ['aside', 'goBack', ...new Set(Object.values(ACTIONS).map((action) => action.key))];

type Copy = Record<string, string>;

function catalogs(): Record<string, Copy> {
  const codes = JSON.parse(readFileSync(join(root, 'locales/manifest.json'), 'utf8')) as string[];
  const read = (code: string) => JSON.parse(readFileSync(join(root, 'locales', code, 'console/error.json'), 'utf8')) as Copy;
  const en = read('en');
  const wanted = [...GROUPS.flatMap((group) => FIELDS.map((field) => group.name + field)), ...SHARED];
  return Object.fromEntries(
    codes.map((code) => {
      const merged = { ...en, ...read(code) };
      const copy = Object.fromEntries(wanted.map((key) => [key, merged[key].replace('{app}', merged.appDashboard)]));
      return [code, copy];
    }),
  );
}

function fontFaces(): string {
  const css = ui('styles/fonts.css');
  return [...css.matchAll(/@font-face\s*\{[^}]*\}/g)]
    .map(([block]) => block)
    .filter((block) => FONTS.some((file) => block.includes(file)))
    .map((block) =>
      block.replace(/url\("\.\.\/fonts\/([^"]+)"\)/, (_, file: string) => {
        const data = readFileSync(join(root, 'ui/fonts', file)).toString('base64');
        return `url(data:font/woff2;base64,${data})`;
      }),
    )
    .join('\n');
}

function tokens(): string {
  const semantic = ui('styles/semantic.css').replace(/^.*url\(.*$/gm, '');
  return ui('styles/brand.css').replace('@import "./semantic.css";', semantic);
}

type BrandColor = 'bb-green-glow' | 'bb-ink';

function brandColor(name: BrandColor): string {
  const value = tokens().match(new RegExp(`--${name}:\\s*(#[0-9a-fA-F]{3,8})\\s*;`))?.[1];
  if (!value) throw new Error(`ui/styles/brand.css has no color token --${name}`);
  return value;
}

function mascot(): string {
  const palette = { head: brandColor('bb-green-glow'), eye: brandColor('bb-ink') };
  const { inner } = parts(MASCOT.name, { size: MASCOT.size, palette, background: false });
  return `<svg viewBox="0 0 100 100" aria-hidden="true" data-error-bolota="${MASCOT.name}" data-size="${MASCOT.size}" data-head="${palette.head}" data-eye="${palette.eye}"><g data-pose>${inner}</g></svg>`;
}

function digit(from: number, to?: number): string {
  return `{{ slice (printf "%d" .StatusCode) ${from}${to === undefined ? '' : ` ${to}`} }}`;
}

const BASE = `*,*::before,*::after{box-sizing:border-box}
html,body{margin:0;min-height:100%;background:var(--bb-black);color:var(--bb-white);-webkit-font-smoothing:antialiased}`;

async function script(): Promise<string> {
  const built = await Bun.build({ entrypoints: [join(import.meta.dir, 'client.ts')], minify: true, target: 'browser' });
  if (!built.success) throw new AggregateError(built.logs, 'client bundle failed');
  return (await built.outputs[0].text()).trim();
}

function escape(text: string): string {
  return text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
}

function condition(group: Group): string {
  return group.codes.length === 1
    ? `eq .StatusCode ${group.codes[0]}`
    : `or ${group.codes.map((code) => `(eq .StatusCode ${code})`).join(' ')}`;
}

function branches(render: (group: Group) => string): string {
  const named = GROUPS.filter((group) => group.codes.length > 0);
  const server = GROUPS.find((group) => group.name === 'server')!;
  const fallback = GROUPS.find((group) => group.name === 'unexpected')!;
  const head = named.map((group, i) => `{{ ${i === 0 ? 'if' : 'else if'} ${condition(group)} }}${render(group)}`).join('');
  return `${head}{{ else if ge .StatusCode 500 }}${render(server)}{{ else }}${render(fallback)}{{ end }}`;
}

function primary(group: Group, en: Copy): string {
  const action = ACTIONS[group.action];
  return button('primary', `href="${action.href}"`, action.key, en);
}

function button(variant: 'primary' | 'secondary', attributes: string, key: string, en: Copy): string {
  return `<a class="bb-btn bb-btn--${variant} bb-error-scene__action" ${attributes}><i class="bb-btn__mark" aria-hidden="true"></i><span class="bb-btn__content" data-copy="${key}">${escape(en[key])}</span></a>`;
}

function page(copy: Record<string, Copy>, css: string, js: string, svg: string): string {
  const en = copy.en;
  const field = (name: string) => branches((group) => escape(en[group.name + name]));
  return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<meta name="color-scheme" content="dark">
<title>{{ .StatusCode }}: ItsBagelBot</title>
<style>${css}</style>
</head>
<body>
<main class="bb-error-scene" aria-labelledby="error-title" data-group="${branches((group) => group.name)}">
<div class="bb-light-field bb-light-field--bleed" aria-hidden="true"></div>
<div class="bb-error-scene__orbs" aria-hidden="true"><span class="bb-orb bb-orb--halo bb-orb--green bb-error-scene__orb"></span><span class="bb-orb bb-orb--halo bb-orb--tan bb-error-scene__orb bb-error-scene__orb--two"></span></div>
<div class="bb-error-scene__content">
<p class="bb-error-scene__eyebrow"><span>{{ .StatusCode }}</span> · <b data-copy="*Eyebrow">${field('Eyebrow')}</b></p>
<p class="bb-error-scene__code" aria-hidden="true">${digit(0, 1)}<span class="bb-error-scene__perch">${digit(1, 2)}<span class="bb-error-scene__mascot">${svg}</span></span>${digit(2)}</p>
<h1 class="bb-error-scene__title" id="error-title" data-copy="*Title">${field('Title')}</h1>
<p class="bb-error-scene__desc" data-copy="*Description">${field('Description')}</p>
<div class="bb-error-scene__actions">${branches((group) => primary(group, en))}${button('secondary', 'href="/" data-error-back', 'goBack', en)}</div>
<p class="bb-error-scene__aside" data-copy="aside">${escape(en.aside)}</p>
</div>
</main>
<script type="application/json" id="error-copy">${JSON.stringify(copy).replace(/</g, '\\u003c')}</script>
<script>${js}</script>
</body>
</html>
`;
}

async function render(): Promise<string> {
  const css = [fontFaces(), tokens(), BASE, ui('styles/orbs.css'), ui('styles/elements/light-field.css'), ui('styles/elements/button.css'), ui('styles/elements/error-scene.css'), '.bb-error-scene__eyebrow b{font-weight:inherit}'].join('\n');
  const js = await script();
  const copy = catalogs();
  const svg = mascot();
  for (const [name, asset] of [['css', css], ['js', js], ['copy', JSON.stringify(copy)], ['mascot', svg]]) {
    if (asset.includes('{{')) throw new Error(`${name} contains "{{", which error-pages parses as a Go template action`);
  }
  return page(copy, css, js, svg);
}

const next = await render();
if (process.argv.includes('--check')) {
  let current = '';
  try {
    current = readFileSync(target, 'utf8');
  } catch {}
  if (current !== next) {
    console.error('gen-error-page: deploy/k8s/config/error-pages.html is stale. Run `bun scripts/error-page/gen.ts` and commit the result.');
    process.exit(1);
  }
  console.log('error page template is current');
} else {
  writeFileSync(target, next);
  console.log(`gen-error-page: wrote ${target} (${next.length} bytes)`);
}
