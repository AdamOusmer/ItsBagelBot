// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { readFileSync, readdirSync } from 'node:fs';
import { unlink } from 'node:fs/promises';
import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import Bolota from '../svelte/Bolota.svelte';
import { flags } from '../lib/flags';
import { FOOTER_CREW } from '../lib/footer-crew';
import { icons } from '../lib/icons';
import { normalise } from '../test/normalise';
import { CASES, goProps, goSlots, type TwinCase } from '../test/go-twin.cases';

const OUT = new URL('../templates/', import.meta.url);
const LOGIN_HERO = new URL('../../web/kit/components/LoginHero.svelte', import.meta.url);
const PALETTE_NAMES = ['green', 'tan', 'pale'];

type Seat = { name: string; x: number; row: string; size: number; palette: number; wide?: boolean };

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

function seatsFromLoginHero(): { palettes: { head: string; eye: string }[]; seats: Seat[] } {
  const source = readFileSync(LOGIN_HERO, 'utf8');
  const literal = (name: string): string => {
    const start = source.indexOf('= [', source.indexOf(`const ${name}`)) + 2;
    return source.slice(start, source.indexOf('\n  ];', start) + 4);
  };
  const palettes = new Function(`return ${literal('PALETTES')}`)();
  const seats = new Function(`return ${literal('SEATS')}`)();
  return { palettes, seats };
}

function loginCrowd(): string {
  const { palettes, seats } = seatsFromLoginHero();
  const items = seats.map((seat, i) => {
    const face = renderSvelte(
      Bolota,
      { name: seat.name, size: seat.size, palette: palettes[seat.palette], motionState: 'idle', active: true, gate: true, class: 'seat__bolota' },
      {},
    ).replace(
      '<svg class="bolota',
      `<svg${bolotaDataAttrs({ name: seat.name, palette: PALETTE_NAMES[seat.palette], motion: 'idle', active: true, gate: true })} class="bolota`,
    );
    const wide = seat.wide ? ' seat--wide' : '';
    return `<div class="seat seat--${seat.row}${wide}" style="--x: ${seat.x}%; --s: ${seat.size}px; --d: ${(i * 37) % 11}"><div class="bob">${face}</div></div>`;
  });
  return `<div class="crowd" aria-hidden="true">${items.join('')}</div>\n`;
}

const json = (value: unknown): string => `${JSON.stringify(value, null, 2)}\n`;

export function artifacts(): Map<string, string> {
  const out = new Map<string, string>();
  for (const kase of CASES) {
    out.set(`testdata/${kase.name}.props.json`, json({ template: kase.template, props: goProps(kase), slots: goSlots(kase) }));
    out.set(`testdata/${kase.name}.html`, `${renderCase(kase)}\n`);
  }
  out.set('views/login_crowd.html', loginCrowd());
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
