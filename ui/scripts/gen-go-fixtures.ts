// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { readdirSync } from 'node:fs';
import { unlink } from 'node:fs/promises';
import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import StudioScene from '../svelte/StudioScene.svelte';
import { cast, interaction, warmth } from '../lib/studio';
import { flags } from '../lib/flags';
import { FOOTER_CREW } from '../lib/footer-crew';
import { icons } from '../lib/icons';
import { normalise } from '../test/normalise';
import { CASES, goProps, goSlots, type TwinCase } from '../test/go-twin.cases';

const OUT = new URL('../templates/', import.meta.url);

const stripScopedClasses = (html: string): string => html.replace(/ svelte-[a-z0-9]+/g, '');

function renderSvelte(component: unknown, props: Record<string, unknown>, slots: Record<string, string>): string {
  const snippets = Object.fromEntries(
    Object.entries(slots).map(([name, html]) => [
      name === 'default' ? 'children' : name,
      createRawSnippet(() => ({ render: () => html })),
    ]),
  );
  const { body } = render(component as never, { props: { ...props, ...snippets } as never });
  return normalise(stripScopedClasses(body));
}

function bolotaDataAttrs(go: Record<string, unknown>): string {
  const pairs: [string, unknown][] = [
    ['data-bolota', go.name],
    ['data-palette', go.palette],
    ['data-motion', go.motion],
    ['data-expression', go.expression],
  ];
  const flagsOn = ['active', 'gate', 'follow'].filter((flag) => go[flag]).map((flag) => ` data-${flag}`);
  const values = pairs.filter(([, value]) => value).map(([key, value]) => ` ${key}="${value}"`);
  return values.join('') + flagsOn.join('');
}

function bolotaSlot(html: string, go: Record<string, unknown>): string {
  const label = String(go.title || go.name);
  const klass = go.class ? `bolota ${go.class}` : 'bolota';
  const svg = `<svg class="${klass}" width="${go.size}" height="${go.size}" role="img" aria-label="${label}"${bolotaDataAttrs(go)}></svg>`;
  return html.replace(/<svg [^>]*>[\s\S]*<\/svg>/, svg);
}

function renderCase(kase: TwinCase): string {
  if (kase.markup !== undefined) return kase.markup;
  const html = renderSvelte(kase.component, { ...kase.props, ...kase.attrs }, kase.slots ?? {});
  return kase.bolota ? bolotaSlot(html, kase.go as Record<string, unknown>) : html;
}

function replaceHook(html: string, hook: string, template: string): string {
  if (!html.includes(hook)) throw new Error(`Missing studio hook: ${hook}`);
  return html.replace(hook, template);
}

function studioScene(): string {
  const { body } = render(StudioScene);
  let scene = stripScopedClasses(body)
    .replace(/<!--[\s\S]*?-->/g, '')
    .replace(/>\s+</g, '><');
  const field = '<div class="bb-light-field" aria-hidden="true"></div>';
  scene = replaceHook(scene, field, `{{template "ui::light_field" (bbDict "Warmth" ${warmth})}}`);
  for (const { name, pose, tone } of cast) {
    const attrs = bolotaDataAttrs({ name, palette: tone, expression: pose, ...interaction });
    const label = `aria-label="${name}"`;
    scene = replaceHook(scene, label, label + attrs);
  }
  return scene + '\n';
}

const json = (value: unknown): string => `${JSON.stringify(value, null, 2)}\n`;

export function artifacts(): Map<string, string> {
  const out = new Map<string, string>();
  for (const kase of CASES) {
    out.set(`testdata/${kase.name}.props.json`, json({ template: kase.template, props: goProps(kase), slots: goSlots(kase) }));
    out.set(`testdata/${kase.name}.html`, `${renderCase(kase)}\n`);
  }
  out.set('views/studio_scene.html', studioScene());
  out.set('data/icons.json', json(icons));
  out.set('data/flags.json', json(flags));
  out.set('data/crew.json', json(FOOTER_CREW.map((seat) => seat.size)));
  return out;
}

if (import.meta.main) {
  const files = artifacts();
  const orphans = readdirSync(new URL('testdata/', OUT)).filter((file) => !files.has(`testdata/${file}`));
  await Promise.all(orphans.map((file) => unlink(new URL(`testdata/${file}`, OUT))));
  await Promise.all([...files].map(([path, text]) => Bun.write(new URL(path, OUT), text)));
  console.log(`wrote ${files.size} files under ui/templates`);
}
