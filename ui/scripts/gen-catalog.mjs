// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

const ROOT = new URL('..', import.meta.url).pathname;
const CATALOG = join(ROOT, 'CATALOG.md');

const FAMILY = {
  Heading: 'Typography', Text: 'Typography', Eyebrow: 'Typography', Lead: 'Typography',
  Kbd: 'Typography', Code: 'Typography', Label: 'Typography', TextLink: 'Typography',
  VisuallyHidden: 'Typography', SectionHeading: 'Typography',
  Container: 'Layout', Section: 'Layout', Stack: 'Layout', Cluster: 'Layout', Grid: 'Layout',
  Divider: 'Layout', Spacer: 'Layout', AppShell: 'Layout', Scroller: 'Layout',
  InspectorSurface: 'Layout', PageHero: 'Layout', PickerPanel: 'Layout',
  Button: 'Controls', ButtonLink: 'Controls', IconButton: 'Controls', Switch: 'Controls',
  Field: 'Controls', FieldError: 'Controls', Input: 'Controls',
  Select: 'Controls', Textarea: 'Controls', Checkbox: 'Controls', RadioGroup: 'Controls',
  SegmentedControl: 'Controls', SearchInput: 'Controls',
  SwitchRow: 'Controls', Slider: 'Controls', GradientStops: 'Controls', FileDrop: 'Controls', PickerOption: 'Controls', ColorPicker: 'Controls',
  Badge: 'Feedback', StatusDot: 'Feedback', Chip: 'Feedback', Tag: 'Feedback', ToastHost: 'Feedback',
  AlertBanner: 'Feedback', Skeleton: 'Feedback', SkeletonStack: 'Feedback',
  EmptyState: 'Feedback', Modal: 'Feedback', ConfirmDialog: 'Feedback', Tooltip: 'Feedback',
  SaveStatus: 'Feedback', ErrorScene: 'Feedback', ProgressBar: 'Feedback', StepList: 'Feedback',
  Nav: 'Navigation', MobileMenu: 'Navigation', NavLink: 'Navigation', NavGroup: 'Navigation',
  Rail: 'Navigation', RailItem: 'Navigation', Glide: 'Navigation', Topbar: 'Navigation', Dock: 'Navigation',
  SectionNav: 'Navigation', Footer: 'Navigation', Brand: 'Navigation',
  LanguageSwitcher: 'Navigation', SocialRail: 'Navigation', PageHead: 'Navigation',
  PageToolbar: 'Navigation', Hamburger: 'Navigation', EditorFooter: 'Navigation',
  Card: 'Data', CardHead: 'Data', DeckList: 'Data', ManagementRow: 'Data',
  OverviewGrid: 'Data', StatTile: 'Data', AreaSeries: 'Data', Table: 'Data', Icon: 'Data',
  LogTail: 'Data', CounterCard: 'Data', CommunityCard: 'Data', RankingCard: 'Data', HaloPanel: 'Data', DonateCard: 'Data',
  FactList: 'Data', Fact: 'Data', StepCard: 'Data', LinkRow: 'Navigation', DeckLayout: 'Layout', Collapse: 'Layout', Disclosure: 'Layout', Pager: 'Navigation',
  StudioScene: 'Motion', FooterSky: 'Motion', LightField: 'Motion', AudioOrb: 'Motion', BackgroundOrbs: 'Motion', AuroraBg: 'Motion',
  ReadingProgress: 'Motion', NavProgress: 'Motion', CardAtmosphere: 'Motion', Brackets: 'Motion', Sky: 'Motion', AmbientSky: 'Motion',
  Stepper: 'Navigation', PhaseProgress: 'Navigation', Spinner: 'Feedback', LineSeries: 'Data', Mark: 'Feedback', ChatPreview: 'Data',
  ProfileMenu: 'Navigation', SkipLink: 'Navigation', Popover: 'Feedback', CopySurface: 'Controls',
  SetupStage: 'Layout', SetupActions: 'Layout', SetupStep: 'Layout', SetupNote: 'Feedback', VarCard: 'Data',
  Well: 'Layout', Window: 'Layout', JsonTree: 'Data', SwapStack: 'Layout',
  IconTile: 'Data', MarkBadge: 'Data', ActionBar: 'Navigation',
  RoundBadge: 'Feedback', Timeline: 'Data', TimelineItem: 'Data', AvatarPlate: 'Data',
  EditorStage: 'Layout', Bolota: 'Data', CanvasCard: 'Data', OverlayCanvas: 'Data', StatRow: 'Data',
  ListToolbar: 'Navigation', StatusStrip: 'Feedback', AttentionList: 'Feedback',
};

const ADAPTER_NOTE = {
  StudioScene: 'Svelte and Go sign-in scene. Marketing renders the same cast and folds with its interactive Astro illustrations.',
  JsonTree: 'Astro only: static rendering of a parsed response; the dashboard builds the same `bb-json-tree` markup from client state.',
  Window: 'Astro only: a static frame around a screenshot-like body; the title and actions are named slots.',
  PickerPanel: 'Svelte only: interactive anchored dropdown that becomes a modal sheet on mobile.',
  GradientStops: 'Svelte only. Edit gradient colors and positions with the keyboard or pointer.',
  ColorPicker: 'Svelte only: the plane, hue rail and open panel need a client; Astro pages use `Input type="color"`.',
  ToastHost: 'Svelte only: it subscribes to the toast store, and a host with nothing to subscribe to renders nothing.',
  ConfirmDialog: 'Svelte only: a composition of Modal + Button with no CSS of its own, and its two callbacks are the element.',
  FieldError: 'Svelte only: it renders only when a form action has returned an error, which a static page has not.',
  Sky: 'Svelte only: it follows the pointer and a flow\'s progress from client state; a static page has neither.',
  LogTail: 'Svelte only: it pins itself to the newest line as lines arrive and lets go when the reader scrolls up, which needs a client.',
  ProfileMenu: 'Svelte only: an account menu with open state, scrim and Escape handling that only a client has.',
  Popover: 'Svelte only: a non-modal floating sheet with open state and outside dismissal that only a client has.',
  VarCard: 'Svelte only: the compact list form of the variable card; Astro pages build the full card from the `bb-var-card` classes.',
  StepList: 'The navigable form (`onSelect`) is Svelte only; Astro renders the static list.',
  Stepper: 'Clickable steps (`onSelect`) are Svelte only; Astro renders the static rail.',
  LineSeries: 'Width tracking, crosshair and tooltip are Svelte only; Astro renders a static 800px chart.',
  EditorStage: 'Svelte only: floating chrome driven by pan/zoom and viewport state (sheet mode, grip, bound element refs) that only a client has.',
  Dock: 'Astro renders the group buttons only; the group menus open from the Svelte adapter.',
  OverlayCanvas: 'Svelte only: pointer drag, resize handles and snapping guides run against live client state; a static page has nothing to drag.',
  StatRow: 'Svelte only: the summary line under a console page head, whose values load after the page.',
  ListToolbar: 'Svelte only: live search, filters and tabs above a console list.',
  StatusStrip: 'Svelte only: the overview status line, which loads after the page.',
  AttentionList: 'Svelte only: open issues on a console overview, read from live data.',
};

const KEYBOARD = {
  Select: 'Arrows, Home, End, PageUp and PageDown move, typing jumps, Enter or Space picks, Esc closes and refocuses the trigger. Engine: `lib/select.ts`, `lib/overlay-stack.ts`',
  PickerPanel: 'Esc closes the newest panel and refocuses the anchor, Tab leaves and closes it on desktop, the mobile sheet traps focus. Engine: `lib/overlay-stack.ts`',
  Modal: 'Esc closes the topmost modal, Tab stays inside, focus returns to the opener. Engine: `lib/overlay-stack.ts`',
  ConfirmDialog: 'Modal keys, with Cancel taking first focus; danger confirms use role alertdialog. Engine: `lib/overlay-stack.ts`',
  InspectorSurface: 'The sheet form traps focus and Esc closes the topmost overlay; the docked form is page content. Engine: `lib/overlay-stack.ts`',
  Popover: 'Esc closes it while focus is inside and returns focus to the trigger. Engine: `lib/overlay-stack.ts`',
  ProfileMenu: 'Arrows, Home, End and typing move between items, ArrowDown or ArrowUp on a trigger opens the menu, Esc or Tab closes it and refocuses the trigger. Engine: `lib/menu-keys.ts`',
  Dock: 'Svelte group menus take the ProfileMenu keys and Esc returns focus to the group button. Engine: `lib/menu-keys.ts`',
  Rail: 'The chevron toggles its sub list and closed sub links leave the tab order. Engine: none, native buttons and links',
  MobileMenu: 'Opening focuses the first link, Tab cycles between the toggle and the menu, Esc closes and refocuses the toggle. Engine: `lib/nav-menu.ts`',
  Hamburger: 'Enter or Space toggles the mobile menu. Engine: `lib/nav-menu.ts`',
  LanguageSwitcher: 'ArrowDown or ArrowUp on the trigger opens on the current language, arrows, Home, End and typing move, Esc closes. Engine: `lib/lang-switch.ts`',
  SegmentedControl: 'Arrows and Home or End move and select, one tab stop. Engine: `lib/roving-focus.ts`',
  RadioGroup: 'Native radio or checkbox keys. Engine: the browser',
  Slider: 'Arrows step, PageUp and PageDown step by ten, Home and End jump to the limits. Engine: `lib/slider.ts`',
  ColorPicker: 'Arrows nudge the plane and hue, Shift or PageUp and PageDown step by ten, Home and End jump, Enter in the hex field closes. Engine: inline, `lib/overlay-stack.ts`',
  Tooltip: 'Esc dismisses it without moving focus. Engine: `lib/tooltip.ts`',
  Disclosure: 'Enter or Space on the summary toggles it. Engine: `lib/disclosure.ts`',
  OverlayCanvas: 'Arrows nudge the selected box and Shift moves faster. Engine: `lib/box-transform.ts`',
  AreaSeries: 'Arrows move the marker and Esc clears it. Engine: inline',
};

const PROP_RE = /^\s*(?:\/\*\*.*\*\/\s*)?([A-Za-z_$][\w$]*)(\??)\s*:\s*(.+);\s*$/;

function objectLiteralAt(source, open) {
  let depth = 0;
  for (let i = open; i < source.length; i++) {
    if (source[i] === '{') depth++;
    else if (source[i] === '}' && --depth === 0) return source.slice(open + 1, i);
  }
  return null;
}

function propsFromTypeAlias(source) {
  const alias = /\btype (?:Own|Props) = /.exec(source);
  if (!alias) return null;
  const open = /(?:^|[=&]\s*)\{/.exec(source.slice(alias.index + alias[0].length - 2));
  if (!open) return null;
  const at = alias.index + alias[0].length - 2 + open.index + open[0].length - 1;
  const body = objectLiteralAt(source, at);
  return body === null ? null : parseProps(body);
}

function propsFromSvelte(source, file) {
  const aliased = propsFromTypeAlias(source);
  if (aliased) return aliased;
  const start = source.indexOf('}: {');
  if (start === -1) return null;
  const end = source.indexOf('= $props()', start);
  if (end === -1) throw new Error(`${file}: found "}: {" with no "$props()" call after it`);
  const literal = source.slice(start + 4, end);
  return parseProps(literal.slice(0, literal.lastIndexOf('}')));
}

function propsFromAstro(source, file) {
  const start = source.indexOf('interface Props {');
  if (start === -1) return null;
  const end = source.indexOf('\n}', start);
  if (end === -1) throw new Error(`${file}: "interface Props {" is never closed at column 0`);
  return parseProps(source.slice(start + 'interface Props {'.length, end));
}

const isNoise = (line) =>
  !line || line.startsWith('//') || line.startsWith('*') || line.startsWith('/*');

const isInteresting = (prop) => {
  const bare = prop.name.replace(/\*$/, '');
  return bare !== 'class' && bare !== 'children';
};

function collectProp(props, rawLine) {
  const match = PROP_RE.exec(rawLine);
  if (!match || match[1] === '[key') return;
  props.push({ name: match[1] + (match[2] === '?' ? '' : '*'), type: tidy(match[3]) });
}

function parseProps(body) {
  const props = [];
  let depth = 0;
  for (const rawLine of body.split('\n')) {
    if (depth === 0 && !isNoise(rawLine.trim())) collectProp(props, rawLine);
    depth = Math.max(0, depth + countDepth(rawLine));
  }
  return props.filter(isInteresting);
}

const countDepth = (line) =>
  (line.match(/[{(]/g) ?? []).length - (line.match(/[})]/g) ?? []).length;

const tidy = (type) =>
  type.replace(/\s+/g, ' ').trim().replace(/\\/g, '\\\\').replace(/\|/g, '\\|');

function contractOf(source) {
  return [...source.matchAll(/import\s+'\.\.\/(styles\/[^']+\.css)'/g)].map((m) => m[1]);
}

function read(dir, ext) {
  const out = new Map();
  for (const file of readdirSync(join(ROOT, dir)).sort()) {
    if (!file.endsWith(ext)) continue;
    const name = file.slice(0, -ext.length);
    if (name === 'index') continue;
    out.set(name, readFileSync(join(ROOT, dir, file), 'utf8'));
  }
  return out;
}

const svelte = read('svelte', '.svelte');
const astro = read('astro', '.astro');
const names = [...new Set([...svelte.keys(), ...astro.keys()])].sort();

const unclassified = names.filter((n) => !FAMILY[n]);
if (unclassified.length) {
  console.error(
    `gen-catalog: unclassified adapter(s): ${unclassified.join(', ')}\n` +
      'Add each to the FAMILY map in scripts/gen-catalog.mjs. Family is declared,\n' +
      'not inferred, so that adding a block is a decision about where it belongs.',
  );
  process.exit(1);
}

const unknownKeyboard = Object.keys(KEYBOARD).filter((n) => !names.includes(n));
if (unknownKeyboard.length) {
  console.error(
    `gen-catalog: KEYBOARD names unknown block(s): ${unknownKeyboard.join(', ')}\n` +
      'Each KEYBOARD key must match an adapter name.',
  );
  process.exit(1);
}

const FAMILIES = ['Typography', 'Layout', 'Controls', 'Feedback', 'Navigation', 'Data', 'Motion'];

const rows = names.map((name) => {
  const sv = svelte.get(name);
  const as = astro.get(name);
  const props = (sv ? propsFromSvelte(sv, `svelte/${name}.svelte`) : null) ??
    (as ? propsFromAstro(as, `astro/${name}.astro`) : null) ?? [];
  const adapters = [sv && 'svelte', as && 'astro'].filter(Boolean).join(' + ');
  return {
    name,
    family: FAMILY[name],
    props,
    adapters,
    status: sv && as ? 'stable' : `${sv ? 'svelte' : 'astro'}-only`,
    contract: [...new Set([...contractOf(sv ?? ''), ...contractOf(as ?? '')])].sort().join(', '),
    note: ADAPTER_NOTE[name] ?? '',
    keys: KEYBOARD[name] ?? '',
  };
});

let body = `<!-- GENERATED by scripts/gen-catalog.mjs. Do not edit by hand.
     Run \`bun scripts/gen-catalog.mjs\` after adding or changing an adapter;
     \`bun run check\` fails when this file is stale. -->

# @bagel/ui block catalog

Every block the library ships, by family. **${rows.length}** blocks;
**${rows.filter((r) => r.adapters.includes('+')).length}** ship both adapters.

A \`*\` after a prop name means it is required. \`class\` and \`children\` are
omitted: nearly every block takes both, and listing them ${rows.length} times
would bury the props that differ. Every block also forwards unknown attributes
to its outermost element.

Import from \`@bagel/ui/svelte\` or \`@bagel/ui/astro\` (barrels), or from the
per-file subpath when you want exactly one element's CSS in the bundle.
`;

for (const family of FAMILIES) {
  const inFamily = rows.filter((r) => r.family === family);
  if (!inFamily.length) continue;
  body += `\n## ${family}\n\n| Block | Props | Adapters | Status | Contract |\n| --- | --- | --- | --- | --- |\n`;
  for (const row of inFamily) {
    const props = row.props.length
      ? row.props.map((p) => `\`${p.name}\`: ${p.type}`).join('<br>')
      : 'none';
    const adapters = [row.adapters, row.note && `*${row.note}*`, row.keys && `*Keyboard: ${row.keys}*`]
      .filter(Boolean)
      .join('<br>');
    body += `| **${row.name}** | ${props} | ${adapters} | ${row.status} | ${row.contract ? `\`${row.contract}\`` : 'none'} |\n`;
  }
}

for (const [dir, ext, source] of [
  ['svelte', '.svelte', svelte],
  ['astro', '.astro', astro],
]) {
  const barrel = readFileSync(join(ROOT, dir, 'index.ts'), 'utf8');
  const missing = [...source.keys()].filter(
    (name) => !barrel.includes(`from './${name}${ext}'`),
  );
  if (missing.length) {
    console.error(
      `gen-catalog: ${dir}/index.ts does not export: ${missing.join(', ')}\n` +
        'Every adapter is part of the public surface; add it to the barrel.',
    );
    process.exit(1);
  }
}

const check = process.argv.includes('--check');
const current = (() => {
  try {
    return readFileSync(CATALOG, 'utf8');
  } catch {
    return null;
  }
})();

if (check) {
  if (current !== body) {
    console.error(
      'gen-catalog: CATALOG.md is stale. Run `bun scripts/gen-catalog.mjs` and commit the diff.',
    );
    process.exit(1);
  }
  console.log(`catalog is current (${rows.length} blocks)`);
} else {
  writeFileSync(CATALOG, body);
  console.log(`wrote CATALOG.md (${rows.length} blocks)`);
}
