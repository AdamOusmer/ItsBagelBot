// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { createRawSnippet } from 'svelte';
import { normalise } from './normalise';
import { render } from 'svelte/server';
import { experimental_AstroContainer } from 'astro/container';
import SvelteFixture from './fixture.svelte';
import AstroFixture from './fixture.astro';
import SvelteLightField from '../svelte/LightField.svelte';
import AstroLightField from '../astro/LightField.astro';
import SvelteNavLink from '../svelte/NavLink.svelte';
import AstroNavLink from '../astro/NavLink.astro';
import SvelteBadge from '../svelte/Badge.svelte';
import AstroBadge from '../astro/Badge.astro';
import SvelteChatPreview from '../svelte/ChatPreview.svelte';
import AstroChatPreview from '../astro/ChatPreview.astro';
import SvelteChip from '../svelte/Chip.svelte';
import AstroChip from '../astro/Chip.astro';
import SvelteEmptyState from '../svelte/EmptyState.svelte';
import AstroEmptyState from '../astro/EmptyState.astro';
import SvelteField from '../svelte/Field.svelte';
import AstroField from '../astro/Field.astro';
import SvelteSearchInput from '../svelte/SearchInput.svelte';
import AstroSearchInput from '../astro/SearchInput.astro';
import SvelteStatTile from '../svelte/StatTile.svelte';
import AstroStatTile from '../astro/StatTile.astro';
import SvelteSwitch from '../svelte/Switch.svelte';
import AstroSwitch from '../astro/Switch.astro';

const FIXTURE_HTML = '<p class="bb-fixture" data-fixture>hello</p>';

test('svelte adapter emits the contract markup', () => {
  const { body } = render(SvelteFixture, { props: { text: 'hello' } });
  expect(normalise(body)).toBe(FIXTURE_HTML);
});

test('astro adapter emits the contract markup', async () => {
  const container = await experimental_AstroContainer.create();
  const html = await container.renderToString(AstroFixture, {
    props: { text: 'hello' },
  });
  expect(normalise(html)).toBe(FIXTURE_HTML);
});

test('the two adapters agree', async () => {
  const container = await experimental_AstroContainer.create();
  const svelte = normalise(
    render(SvelteFixture, { props: { text: 'parity' } }).body,
  );
  const astro = normalise(
    await container.renderToString(AstroFixture, { props: { text: 'parity' } }),
  );
  expect(svelte).toBe(astro);
});

const LIGHT_FIELD_HTML =
  '<div class="bb-light-field" aria-hidden="true"></div>';

test('light field: both adapters emit the contract markup', async () => {
  const container = await experimental_AstroContainer.create();
  const svelte = normalise(render(SvelteLightField, { props: {} }).body);
  const astro = normalise(await container.renderToString(AstroLightField, { props: {} }));

  expect(svelte).toBe(LIGHT_FIELD_HTML);
  expect(astro).toBe(LIGHT_FIELD_HTML);
});

test('light field: the class and warmth props agree', async () => {
  const props = { class: 'bb-light-field--bleed', warmth: 0.4 };
  const container = await experimental_AstroContainer.create();
  const svelte = normalise(render(SvelteLightField, { props }).body);
  const astro = normalise(await container.renderToString(AstroLightField, { props }));

  expect(svelte).toBe(
    '<div class="bb-light-field bb-light-field--bleed" aria-hidden="true"></div>',
  );
  expect(astro).toBe(svelte);
});

const NAV_LINK_HTML =
  '<a class="bb-nav-link" href="/pricing">' +
  '<span class="bb-nav-link__label">Pricing</span></a>';

const NAV_LINK_CTA_HTML =
  '<a class="bb-nav-link bb-nav-link--cta bb-btn bb-btn--go-solid" href="https://example.test/add" ' +
  'aria-current="page" target="_blank" rel="noopener noreferrer">' +
  '<span class="bb-nav-link__label">Add</span></a>';

const NAV_LINK_DISABLED_HTML =
  '<span class="bb-nav-link bb-nav-link--block" aria-disabled="true">' +
  '<span class="bb-nav-link__label">Loyalty</span>' +
  '<span class="bb-nav-link__hint">Broadcaster only</span></span>';

const NAV_LINK_CASES: { name: string; props: Record<string, unknown>; html: string }[] = [
  {
    name: 'rail link',
    props: { href: '/pricing', label: 'Pricing' },
    html: NAV_LINK_HTML,
  },
  {
    name: 'current external cta',
    props: {
      href: 'https://example.test/add',
      label: 'Add',
      variant: 'cta',
      current: true,
      external: true,
    },
    html: NAV_LINK_CTA_HTML,
  },
  {
    name: 'disabled block entry',
    props: {
      label: 'Loyalty',
      block: true,
      disabled: true,
      hint: 'Broadcaster only',
    },
    html: NAV_LINK_DISABLED_HTML,
  },
];

for (const testCase of NAV_LINK_CASES) {
  test(`NavLink svelte adapter emits the contract markup: ${testCase.name}`, () => {
    const { body } = render(SvelteNavLink, { props: testCase.props });
    expect(normalise(body)).toBe(testCase.html);
  });

  test(`NavLink astro adapter emits the contract markup: ${testCase.name}`, async () => {
    const container = await experimental_AstroContainer.create();
    const html = await container.renderToString(AstroNavLink, {
      props: testCase.props,
    });
    expect(normalise(html)).toBe(testCase.html);
  });

  test(`NavLink adapters agree: ${testCase.name}`, async () => {
    const container = await experimental_AstroContainer.create();
    const svelte = normalise(render(SvelteNavLink, { props: testCase.props }).body);
    const astro = normalise(
      await container.renderToString(AstroNavLink, { props: testCase.props }),
    );
    expect(svelte).toBe(astro);
  });
}

import { describe } from 'bun:test';
import SvelteButton from './fixtures/button.svelte';
import AstroButton from './fixtures/button.astro';
import SvelteCard from './fixtures/card.svelte';
import AstroCard from './fixtures/card.astro';
import SvelteCardHead from './fixtures/cardhead.svelte';
import AstroCardHead from './fixtures/cardhead.astro';
import SvelteCardAtmosphere from '../svelte/CardAtmosphere.svelte';
import AstroCardAtmosphere from '../astro/CardAtmosphere.astro';
import SveltePageToolbar from '../svelte/PageToolbar.svelte';
import AstroPageToolbar from '../astro/PageToolbar.astro';
import SvelteWell from '../svelte/Well.svelte';
import AstroWell from '../astro/Well.astro';

/* eslint-disable @typescript-eslint/no-explicit-any */
type Adapter = any;

async function pair(
  svelteComponent: Adapter,
  astroComponent: Adapter,
  props: Record<string, unknown>,
): Promise<{ svelte: string; astro: string }> {
  const container = await experimental_AstroContainer.create();
  return {
    svelte: normalise(render(svelteComponent, { props }).body),
    astro: normalise(await container.renderToString(astroComponent, { props })),
  };
}

interface Case {
  name: string;
  svelte: Adapter;
  astro: Adapter;
  props: Record<string, unknown>;
  html: string;
}

function contract({ name, svelte, astro, props, html }: Case) {
  test(name, async () => {
    const rendered = await pair(svelte, astro, props);
    expect(rendered.svelte).toBe(html);
    expect(rendered.astro).toBe(html);
  });
}

describe('Button', () => {
  contract({
    name: 'default variant is primary',
    svelte: SvelteButton,
    astro: AstroButton,
    props: {},
    html: '<button class="bb-btn bb-btn--primary" type="button"><i class="bb-btn__mark" aria-hidden="true"></i><span class="bb-btn__content">Save</span></button>',
  });

  contract({
    name: 'ghost at sm',
    svelte: SvelteButton,
    astro: AstroButton,
    props: { variant: 'ghost', size: 'sm' },
    html: '<button class="bb-btn bb-btn--ghost bb-btn--sm" type="button"><i class="bb-btn__mark" aria-hidden="true"></i><span class="bb-btn__content">Save</span></button>',
  });

  contract({
    name: 'success on primary is the one filled button',
    svelte: SvelteButton,
    astro: AstroButton,
    props: { tone: 'success' },
    html: '<button class="bb-btn bb-btn--go-solid" type="button"><i class="bb-btn__mark" aria-hidden="true"></i><span class="bb-btn__content">Save</span></button>',
  });

  contract({
    name: 'success on secondary is the outlined go',
    svelte: SvelteButton,
    astro: AstroButton,
    props: { variant: 'secondary', tone: 'success' },
    html: '<button class="bb-btn bb-btn--go" type="button"><i class="bb-btn__mark" aria-hidden="true"></i><span class="bb-btn__content">Save</span></button>',
  });

  contract({
    name: 'danger submit',
    svelte: SvelteButton,
    astro: AstroButton,
    props: { tone: 'danger', type: 'submit', class: 'row-act' },
    html: '<button class="bb-btn bb-btn--danger row-act" type="submit"><i class="bb-btn__mark" aria-hidden="true"></i><span class="bb-btn__content">Save</span></button>',
  });

  contract({
    name: 'danger on ghost only reddens the hover',
    svelte: SvelteButton,
    astro: AstroButton,
    props: { variant: 'ghost', tone: 'danger' },
    html: '<button class="bb-btn bb-btn--ghost bb-btn--danger-hover" type="button"><i class="bb-btn__mark" aria-hidden="true"></i><span class="bb-btn__content">Save</span></button>',
  });

  contract({
    name: 'busy is disabled and busy, with a real spinner element',
    svelte: SvelteButton,
    astro: AstroButton,
    props: { busy: true },
    html: '<button class="bb-btn bb-btn--primary is-loading" type="button" disabled aria-busy="true"><i class="bb-btn__mark" aria-hidden="true"></i><span class="bb-btn__content">Save</span><span class="bb-btn__spinner" aria-hidden="true"></span></button>',
  });

  contract({
    name: 'done',
    svelte: SvelteButton,
    astro: AstroButton,
    props: { done: true },
    html: '<button class="bb-btn bb-btn--primary is-done" type="button"><i class="bb-btn__mark" aria-hidden="true"></i><span class="bb-btn__content">Save</span></button>',
  });

  contract({
    name: 'ButtonLink renders an anchor in both adapters',
    svelte: SvelteButton,
    astro: AstroButton,
    props: { link: true, variant: 'secondary' },
    html: '<a class="bb-btn bb-btn--secondary" href="/x"><i class="bb-btn__mark" aria-hidden="true"></i><span class="bb-btn__content">Save</span></a>',
  });
});

describe('Card', () => {
  contract({
    name: 'flat card renders children directly',
    svelte: SvelteCard,
    astro: AstroCard,
    props: {},
    html: '<div class="bb-card">body</div>',
  });

  contract({
    name: 'atmosphere and hover are opt-in attributes, not page classes',
    svelte: SvelteCard,
    astro: AstroCard,
    props: { atmo: true, hover: true, label: '#lofi' },
    html: '<div class="bb-card bb-card--hover"><div class="bb-card-atmo" aria-hidden="true"><span class="bb-card-atmo__ring"></span><span class="bb-card-atmo__sheen"></span></div><span class="bb-card__label">#lofi</span>body</div>',
  });

  contract({
    name: 'banded card grows a housing and a padded body',
    svelte: SvelteCard,
    astro: AstroCard,
    props: { banded: true, atmo: true, label: '01' },
    html: '<div class="bb-card bb-card--band"><span class="bb-card__band"><div class="bb-card-atmo" aria-hidden="true"><span class="bb-card-atmo__ring"></span><span class="bb-card-atmo__sheen"></span></div><span class="bb-card__label">01</span><span class="bb-card__band-inner"><i>B</i></span></span><span class="bb-card__body">body</span></div>',
  });

  contract({
    name: 'stat and sheen modifiers, and an anchor card',
    svelte: SvelteCard,
    astro: AstroCard,
    props: { as: 'a', href: '/x', stat: true, sheen: true, class: 'tile' },
    html: '<a class="bb-card bb-card--stat bb-card--sheen tile" href="/x">body</a>',
  });

  contract({
    name: 'raised modifier lifts the card a depth level',
    svelte: SvelteCard,
    astro: AstroCard,
    props: { raised: true },
    html: '<div class="bb-card bb-card--raised">body</div>',
  });

  contract({
    name: 'glass modifier frosts the surface',
    svelte: SvelteCard,
    astro: AstroCard,
    props: { glass: true },
    html: '<div class="bb-card bb-card--glass">body</div>',
  });
});

describe('CardAtmosphere', () => {
  contract({
    name: 'ring and sheen, hidden from assistive tech',
    svelte: SvelteCardAtmosphere,
    astro: AstroCardAtmosphere,
    props: {},
    html: '<div class="bb-card-atmo" aria-hidden="true"><span class="bb-card-atmo__ring"></span><span class="bb-card-atmo__sheen"></span></div>',
  });
});

describe('PageToolbar', () => {
  contract({
    name: 'a bare toolbar keeps its growing spacer',
    svelte: SveltePageToolbar,
    astro: AstroPageToolbar,
    props: {},
    html: '<div class="bb-toolbar"><div class="bb-toolbar__grow"></div></div>',
  });

  contract({
    name: 'class and attributes land on the toolbar',
    svelte: SveltePageToolbar,
    astro: AstroPageToolbar,
    props: { class: 'filters', role: 'toolbar', 'aria-label': 'Filters' },
    html: '<div class="bb-toolbar filters" role="toolbar" aria-label="Filters"><div class="bb-toolbar__grow"></div></div>',
  });
});

describe('Well', () => {
  contract({
    name: 'control radius by default',
    svelte: SvelteWell,
    astro: AstroWell,
    props: {},
    html: '<div class="bb-well"></div>',
  });

  contract({
    name: 'container modifier, element and extra class',
    svelte: SvelteWell,
    astro: AstroWell,
    props: { container: true, as: 'span', class: 'x' },
    html: '<span class="bb-well bb-well--container x"></span>',
  });
});

describe('CardHead', () => {
  contract({
    name: 'title only',
    svelte: SvelteCardHead,
    astro: AstroCardHead,
    props: {},
    html: '<div class="bb-card-head"><h3 class="bb-card-head__title">Recent</h3></div>',
  });

  contract({
    name: 'list heading with a count',
    svelte: SvelteCardHead,
    astro: AstroCardHead,
    props: { variant: 'list', count: 0, headingLevel: 2 },
    html: '<div class="bb-card-head bb-card-head--list"><h2 class="bb-card-head__title">Recent</h2><span class="bb-card-head__count">0</span></div>',
  });

  contract({
    name: 'with an action link on the contract class',
    svelte: SvelteCardHead,
    astro: AstroCardHead,
    props: { withAction: true },
    html: '<div class="bb-card-head"><h3 class="bb-card-head__title">Recent</h3><a class="bb-card-head__more" href="/x">All</a></div>',
  });

  contract({
    name: 'headingLevel swaps the tag and keeps the class',
    svelte: SvelteCardHead,
    astro: AstroCardHead,
    props: { headingLevel: 4 },
    html: '<div class="bb-card-head"><h4 class="bb-card-head__title">Recent</h4></div>',
  });
});

const PAIRS: {
  name: string;
  svelte: unknown;
  astro: unknown;
  props: Record<string, unknown>;
  slot?: string;
  html: string;
}[] = [
  {
    name: 'Badge',
    svelte: SvelteBadge,
    astro: AstroBadge,
    props: { tone: 'live', mark: 'solid', status: true },
    slot: 'Live',
    html:
      '<span class="bb-tag bb-badge bb-tag--live" role="status">' +
      '<i class="bb-mark" aria-hidden="true"></i>Live</span>',
  },
  {
    name: 'Badge status',
    svelte: SvelteBadge,
    astro: AstroBadge,
    props: { shape: 'status', tone: 'skipped' },
    slot: 'Skipped',
    html: '<span class="bb-tag bb-badge bb-badge--status bb-tag--skipped">Skipped</span>',
  },
  {
    name: 'Chip',
    svelte: SvelteChip,
    astro: AstroChip,
    props: { pressed: true, tone: 'muted' },
    slot: 'Timers',
    html: '<button type="button" class="bb-chip bb-chip--muted is-pressed" aria-pressed="true">Timers</button>',
  },
  {
    name: 'EmptyState',
    svelte: SvelteEmptyState,
    astro: AstroEmptyState,
    props: { title: 'No timers yet', body: 'Add one to get started.' },
    slot: 'cta',
    html:
      '<div class="bb-empty"><p class="bb-empty__title">No timers yet</p>' +
      '<p class="bb-empty__body">Add one to get started.</p>' +
      '<div class="bb-empty__cta">cta</div></div>',
  },
  {
    name: 'Field',
    svelte: SvelteField,
    astro: AstroField,
    props: { label: 'Cooldown', tag: 'default: 5', hint: 'Seconds.', hintId: 'h1' },
    slot: 'control',
    html:
      '<label class="bb-field"><span class="bb-field__label">Cooldown' +
      '<small class="bb-tag bb-tag--quiet bb-field__tag">default: 5</small></span>' +
      ' control <small class="bb-field__hint" id="h1">Seconds.</small></label>',
  },
  {
    name: 'Field with fitted copy',
    svelte: SvelteField,
    astro: AstroField,
    props: { label: 'Cooldown', fitCopy: true, hint: 'Seconds.', hintId: 'h1' },
    slot: 'control',
    html:
      '<label class="bb-field"><span class="bb-field__label"><span class="bb-field__text bb-fit-box">' +
      '<bb-fit mode="block">Cooldown</bb-fit></span></span>' +
      ' control <small class="bb-field__hint" id="h1">Seconds.</small></label>',
  },
  {
    name: 'Field fit',
    svelte: SvelteField,
    astro: AstroField,
    props: { label: 'Cooldown', tag: 'Optional', fit: true },
    slot: 'control',
    html:
      '<label class="bb-field"><span class="bb-field__label"><span class="bb-field__text bb-fit-box">' +
      '<bb-fit mode="block">Cooldown</bb-fit></span><small class="bb-tag bb-tag--quiet bb-field__tag">Optional</small></span>' +
      ' control </label>',
  },
  {
    name: 'SearchInput',
    svelte: SvelteSearchInput,
    astro: AstroSearchInput,
    props: { placeholder: 'Find a command' },
    html:
      '<label class="bb-search bb-input">' +
      '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="11" cy="11" r="7"></circle>' +
      '<path d="m20 20-3.5-3.5"></path></svg>' +
      '<input type="search" class="bb-search__input" placeholder="Find a command" value>' +
      '</label>',
  },
  {
    name: 'StatTile',
    svelte: SvelteStatTile,
    astro: AstroStatTile,
    props: { label: 'Messages', value: '12,904', unit: 'msg', delta: '+4.1%' },
    html:
      '<div class="bb-stat"><div class="bb-stat__head">' +
      '<span class="bb-stat__label">Messages</span></div>' +
      '<div class="bb-stat__value"><span>12,904</span><small>msg</small></div>' +
      '<div class="bb-stat__delta">+4.1%</div></div>',
  },
  {
    name: 'StatTile with fitted copy',
    svelte: SvelteStatTile,
    astro: AstroStatTile,
    props: { label: 'Messages', value: '12,904', fitCopy: true },
    html:
      '<div class="bb-stat"><div class="bb-stat__head">' +
      '<span class="bb-stat__label bb-fit-box"><bb-fit><span data-fit>Messages</span></bb-fit></span></div>' +
      '<div class="bb-stat__value"><span>12,904</span></div></div>',
  },
  {
    name: 'StatTile with a fitted text value',
    svelte: SvelteStatTile,
    astro: AstroStatTile,
    props: { label: 'Access', value: 'Everyone', fitCopy: true, static: true, text: true },
    html:
      '<div class="bb-stat bb-stat--static bb-stat--text"><div class="bb-stat__head">' +
      '<span class="bb-stat__label bb-fit-box"><bb-fit><span data-fit>Access</span></bb-fit></span></div>' +
      '<div class="bb-stat__value bb-fit-box"><bb-fit><span data-fit>Everyone</span></bb-fit></div></div>',
  },
  {
    name: 'Switch',
    svelte: SvelteSwitch,
    astro: AstroSwitch,
    props: { checked: true, label: 'Enable timers', describedby: 'h2' },
    html:
      '<button type="button" class="bb-switch" role="switch" aria-checked="true" ' +
      'aria-label="Enable timers" aria-describedby="h2"></button>',
  },
];

for (const pair of PAIRS) {
  test(`${pair.name}: svelte adapter emits the contract markup`, () => {
    const props = { ...pair.props } as Record<string, unknown>;
    if (pair.slot !== undefined) {
      props.children = createRawSnippet(() => ({ render: () => pair.slot as string }));
    }
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const { body } = render(pair.svelte as any, { props });
    expect(normalise(body)).toBe(pair.html);
  });

  test(`${pair.name}: astro adapter emits the contract markup`, async () => {
    const container = await experimental_AstroContainer.create();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const html = await container.renderToString(pair.astro as any, {
      props: pair.props,
      ...(pair.slot === undefined ? {} : { slots: { default: pair.slot } }),
    });
    expect(normalise(html)).toBe(pair.html);
  });
}

test('badge.css ships no perm ladder and no purple', async () => {
  const css = await Bun.file(new URL('../styles/elements/badge.css', import.meta.url)).text();
  const rules = css.replace(/\/\*[\s\S]*?\*\//g, '');
  expect(rules).not.toMatch(/#d9aaff/i);
  expect(rules).not.toMatch(/everyone|broadcaster|lead_mod/);
});

import { CASES } from './pr10-cases';

for (const parityCase of CASES) {
  const golden = (
    await Bun.file(
      new URL(`./__golden__/${parityCase.name}.html`, import.meta.url).pathname,
    ).text()
  ).trim();

  test(`${parityCase.name}: svelte adapter matches the golden`, () => {
    const { body } = render(parityCase.svelte as never, {
      props: parityCase.props as never,
    });
    expect(normalise(body)).toBe(golden);
  });

  test(`${parityCase.name}: astro adapter matches the golden`, async () => {
    const container = await experimental_AstroContainer.create();
    const html = await container.renderToString(parityCase.astro as never, {
      props: parityCase.props as never,
    });
    expect(normalise(html)).toBe(golden);
  });
}

import SvelteAlertBanner from '../svelte/AlertBanner.svelte';
import AstroAlertBanner from '../astro/AlertBanner.astro';
import SvelteMark from '../svelte/Mark.svelte';
import AstroMark from '../astro/Mark.astro';
import SvelteDeckList from '../svelte/DeckList.svelte';
import AstroDeckList from '../astro/DeckList.astro';
import SvelteOverviewGrid from '../svelte/OverviewGrid.svelte';
import AstroOverviewGrid from '../astro/OverviewGrid.astro';
import SvelteManagementRow from '../svelte/ManagementRow.svelte';
import AstroManagementRow from '../astro/ManagementRow.astro';
import SvelteEditorFooter from '../svelte/EditorFooter.svelte';
import AstroEditorFooter from '../astro/EditorFooter.astro';
import SvelteSaveStatus from '../svelte/SaveStatus.svelte';
import AstroSaveStatus from '../astro/SaveStatus.astro';
import SvelteModal from '../svelte/Modal.svelte';
import AstroModal from '../astro/Modal.astro';
import SvelteInspectorSurface from '../svelte/InspectorSurface.svelte';
import AstroInspectorSurface from '../astro/InspectorSurface.astro';
import SveltePageHero from '../svelte/PageHero.svelte';
import AstroPageHero from '../astro/PageHero.astro';
import SvelteSectionHeading from '../svelte/SectionHeading.svelte';
import AstroSectionHeading from '../astro/SectionHeading.astro';
import SvelteTextLink from '../svelte/TextLink.svelte';
import AstroTextLink from '../astro/TextLink.astro';
import SvelteBrackets from '../svelte/Brackets.svelte';
import AstroBrackets from '../astro/Brackets.astro';
import SvelteReadingProgress from '../svelte/ReadingProgress.svelte';
import AstroReadingProgress from '../astro/ReadingProgress.astro';

const LIGHT_FIELD = '<div class="bb-light-field" aria-hidden="true"></div>';

const REMAINING: {
  name: string;
  svelte: unknown;
  astro: unknown;
  props: Record<string, unknown>;
  html: string;
}[] = [
  {
    name: 'AlertBanner: danger',
    svelte: SvelteAlertBanner,
    astro: AstroAlertBanner,
    props: {},
    html: '<div class="bb-alert bb-alert--danger" role="alert"><span class="bb-alert__msg"></span></div>',
  },
  {
    name: 'AlertBanner: accent top bar',
    svelte: SvelteAlertBanner,
    astro: AstroAlertBanner,
    props: { tone: 'warm', placement: 'top', role: 'status', class: 'host' },
    html: '<div class="bb-alert bb-alert--warm bb-alert--top host" role="status"><span class="bb-alert__msg"></span></div>',
  },
  {
    name: 'AlertBanner: stack',
    svelte: SvelteAlertBanner,
    astro: AstroAlertBanner,
    props: { tone: 'warning', role: 'note', flush: true, stack: true },
    html: '<div class="bb-alert bb-alert--warning bb-alert--flush bb-alert--stack" role="note"><span class="bb-alert__msg"></span></div>',
  },
  {
    name: 'Mark: dash',
    svelte: SvelteMark,
    astro: AstroMark,
    props: { variant: 'dash' },
    html: '<i class="bb-mark bb-mark--dash" aria-hidden="true"></i>',
  },
  {
    name: 'DeckList: default',
    svelte: SvelteDeckList,
    astro: AstroDeckList,
    props: {},
    html: '<div class="bb-card bb-deck-list"></div>',
  },
  {
    name: 'DeckList: plain',
    svelte: SvelteDeckList,
    astro: AstroDeckList,
    props: { plain: true },
    html: '<div class="bb-card bb-deck-list bb-deck-list--plain"></div>',
  },
  {
    name: 'DeckList: as section',
    svelte: SvelteDeckList,
    astro: AstroDeckList,
    props: { as: 'section', class: 'timers' },
    html: '<section class="bb-card bb-deck-list timers"></section>',
  },
  {
    name: 'DeckList: as ul',
    svelte: SvelteDeckList,
    astro: AstroDeckList,
    props: { as: 'ul' },
    html: '<ul class="bb-card bb-deck-list"></ul>',
  },
  {
    name: 'OverviewGrid: default',
    svelte: SvelteOverviewGrid,
    astro: AstroOverviewGrid,
    props: {},
    html: '<div class="bb-ov-row"><div class="bb-ov-row__main"></div><div class="bb-ov-row__side"></div></div>',
  },
  {
    name: 'ManagementRow: default',
    svelte: SvelteManagementRow,
    astro: AstroManagementRow,
    props: {},
    html:
      '<div class="bb-row row-shell">' +
      '<button class="bb-row__primary" type="button" aria-expanded="false"></button>' +
      '</div>',
  },
  {
    name: 'ManagementRow: selected',
    svelte: SvelteManagementRow,
    astro: AstroManagementRow,
    props: { selected: true, expanded: true, controls: 'insp', disabled: true, accent: true },
    html:
      '<div class="bb-row row-shell bb-row--accent is-selected is-off">' +
      '<button class="bb-row__primary" type="button" aria-expanded="true" aria-controls="insp" aria-current="true"></button>' +
      '</div>',
  },
  {
    name: 'ManagementRow: wrap and stacked actions',
    svelte: SvelteManagementRow,
    astro: AstroManagementRow,
    props: { wrap: true, stackActions: true },
    html:
      '<div class="bb-row row-shell bb-row--wrap bb-row--stack-actions">' +
      '<button class="bb-row__primary" type="button" aria-expanded="false"></button>' +
      '</div>',
  },
  {
    name: 'ManagementRow: corner actions',
    svelte: SvelteManagementRow,
    astro: AstroManagementRow,
    props: { cornerActions: true },
    html:
      '<div class="bb-row row-shell bb-row--corner-actions">' +
      '<button class="bb-row__primary" type="button" aria-expanded="false"></button>' +
      '</div>',
  },
  {
    name: 'EditorFooter: idle',
    svelte: SvelteEditorFooter,
    astro: AstroEditorFooter,
    props: {},
    html:
      '<div class="bb-editor-foot">' +
      '<span class="bb-editor-foot__status" role="status" aria-live="polite"></span>' +
      '<span class="bb-editor-foot__acts">' +
      '<button class="bb-btn bb-btn--ghost" type="button">' +
      '<i class="bb-btn__mark" aria-hidden="true"></i>' +
      '<span class="bb-btn__content">Cancel</span></button>' +
      '<button class="bb-btn bb-btn--primary" type="submit">' +
      '<i class="bb-btn__mark" aria-hidden="true"></i>' +
      '<span class="bb-btn__content">Save</span></button>' +
      '</span></div>',
  },
  {
    name: 'EditorFooter: saving',
    svelte: SvelteEditorFooter,
    astro: AstroEditorFooter,
    props: { status: 'saving', dirty: true },
    html:
      '<div class="bb-editor-foot">' +
      '<span class="bb-editor-foot__status" role="status" aria-live="polite">' +
      '<span class="bb-editor-foot__s bb-editor-foot__s--saving">Saving…</span></span>' +
      '<span class="bb-editor-foot__acts">' +
      '<button class="bb-btn bb-btn--ghost" type="button">' +
      '<i class="bb-btn__mark" aria-hidden="true"></i>' +
      '<span class="bb-btn__content">Cancel</span></button>' +
      '<button class="bb-btn bb-btn--primary" type="submit" disabled>' +
      '<i class="bb-btn__mark" aria-hidden="true"></i>' +
      '<span class="bb-btn__content">Saving…</span></button>' +
      '</span></div>',
  },
  {
    name: 'SaveStatus: live',
    svelte: SvelteSaveStatus,
    astro: AstroSaveStatus,
    props: { state: 'live' },
    html:
      '<span class="bb-tag bb-tag--live" role="status">' +
      '<i class="bb-mark" aria-hidden="true"></i>Live' +
      '<i class="bb-sweep" aria-hidden="true"></i></span>',
  },
  {
    name: 'SaveStatus: error compact',
    svelte: SvelteSaveStatus,
    astro: AstroSaveStatus,
    props: { state: 'error', compact: true },
    html:
      '<span class="bb-tag bb-tag--danger" role="status">' +
      '<i class="bb-mark bb-mark--hollow" aria-hidden="true"></i></span>',
  },
  {
    name: 'Modal: labelled by aria-label',
    svelte: SvelteModal,
    astro: AstroModal,
    props: { open: true, label: 'Celebration' },
    html:
      '<div class="bb-modal" style="z-index: 200">' +
      '<button class="bb-modal__backdrop" type="button" aria-label="Close"></button>' +
      '<div class="bb-modal__card" role="dialog" aria-modal="true" tabindex="-1" aria-label="Celebration" data-lenis-prevent></div>' +
      '</div>',
  },
  {
    name: 'InspectorSurface: docked',
    svelte: SvelteInspectorSurface,
    astro: AstroInspectorSurface,
    props: { open: true, title: 'Timer', controls: 'insp-body' },
    html:
      '<aside class="bb-surface bb-card bb-surface--docked" aria-label="Timer">' +
      '<div class="bb-surface__head">' +
      '<span class="bb-surface__tag bb-tag bb-tag--bare">Timer</span>' +
      '<button class="bb-surface__close" type="button" aria-label="Close">' +
      '<svg class="bb-icon" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
      '<path d="M18 6L6 18M6 6l12 12"></svg></button></div>' +
      '<div class="bb-surface__body" id="insp-body"></div></aside>',
  },
  {
    name: 'PageHero: full',
    svelte: SveltePageHero,
    astro: AstroPageHero,
    props: { eyebrow: 'Pricing', title: 'Simple pricing', description: 'One plan.' },
    html:
      '<header class="bb-page-hero">' +
      LIGHT_FIELD +
      '<div class="bb-page-hero__inner">' +
      '<span class="bb-eyebrow bb-eyebrow--ruled bb-page-hero__eyebrow"><bb-fit>Pricing</bb-fit></span>' +
      '<h1 class="bb-page-hero__title"><bb-fit mode="block">Simple pricing</bb-fit></h1>' +
      '<p class="bb-page-hero__desc"><bb-fit mode="block">One plan.</bb-fit></p></div></header>',
  },
  {
    name: 'PageHero: title only',
    svelte: SveltePageHero,
    astro: AstroPageHero,
    props: { title: 'Contact' },
    html:
      '<header class="bb-page-hero">' +
      LIGHT_FIELD +
      '<div class="bb-page-hero__inner">' +
      '<h1 class="bb-page-hero__title"><bb-fit mode="block">Contact</bb-fit></h1></div></header>',
  },
  {
    name: 'SectionHeading: left with eyebrow',
    svelte: SvelteSectionHeading,
    astro: AstroSectionHeading,
    props: { eyebrow: 'Safety', title: 'Layers', align: 'left' },
    html:
      '<div class="bb-section-heading bb-section-heading--left">' +
      '<div class="bb-section-heading__meta reveal-in">' +
      '<span class="bb-section-heading__eyebrow"><bb-fit>Safety</bb-fit></span></div>' +
      '<h2 class="bb-section-heading__title reveal-in" style="--reveal-i: 1"><bb-fit mode="block">Layers</bb-fit></h2></div>',
  },
  {
    name: 'SectionHeading: display',
    svelte: SvelteSectionHeading,
    astro: AstroSectionHeading,
    props: { title: 'Games', align: 'left', variant: 'display' },
    html:
      '<div class="bb-section-heading bb-section-heading--left bb-section-heading--display">' +
      '<h2 class="bb-section-heading__title reveal-in" style="--reveal-i: 1"><bb-fit mode="block">Games</bb-fit></h2></div>',
  },
  {
    name: 'SectionHeading: bare',
    svelte: SvelteSectionHeading,
    astro: AstroSectionHeading,
    props: { title: 'Games' },
    html:
      '<div class="bb-section-heading bb-section-heading--center">' +
      '<h2 class="bb-section-heading__title reveal-in" style="--reveal-i: 1"><bb-fit mode="block">Games</bb-fit></h2></div>',
  },
  {
    name: 'TextLink: default',
    svelte: SvelteTextLink,
    astro: AstroTextLink,
    props: { href: '/docs', label: 'Go' },
    html:
      '<a class="bb-text-link" href="/docs" aria-label="Go">' +
      '<span class="bb-text-link__mask" aria-hidden="true">' +
      '<span class="bb-text-link__row bb-text-link__row--rest">' +
      '<span class="bb-text-link__glyph" style="--gi: 0;">G</span>' +
      '<span class="bb-text-link__glyph" style="--gi: 1;">o</span></span>' +
      '<span class="bb-text-link__row bb-text-link__row--over">' +
      '<span class="bb-text-link__glyph" style="--gi: 0;">G</span>' +
      '<span class="bb-text-link__glyph" style="--gi: 1;">o</span></span></span></a>',
  },
  {
    name: 'TextLink: active external sized',
    svelte: SvelteTextLink,
    astro: AstroTextLink,
    props: { href: 'https://example.test', label: 'X', current: true, external: true, size: '1rem' },
    html:
      '<a class="bb-text-link is-active" href="https://example.test" aria-label="X" ' +
      'aria-current="page" target="_blank" rel="noopener noreferrer" style="--text-link-size: 1rem;">' +
      '<span class="bb-text-link__mask" aria-hidden="true">' +
      '<span class="bb-text-link__row bb-text-link__row--rest">' +
      '<span class="bb-text-link__glyph" style="--gi: 0;">X</span></span>' +
      '<span class="bb-text-link__row bb-text-link__row--over">' +
      '<span class="bb-text-link__glyph" style="--gi: 0;">X</span></span></span></a>',
  },
  {
    name: 'Brackets: page',
    svelte: SvelteBrackets,
    astro: AstroBrackets,
    props: {},
    html:
      '<div class="bb-ornaments bb-ornaments--page" aria-hidden="true">' +
      '<div class="bb-corner bb-corner--bl"></div>' +
      '<div class="bb-corner bb-corner--br"></div>' +
      '<div class="bb-ornament-label"></div></div>',
  },
  {
    name: 'Brackets: loader',
    svelte: SvelteBrackets,
    astro: AstroBrackets,
    props: { variant: 'loader' },
    html:
      '<div class="bb-ornaments bb-ornaments--loader" aria-hidden="true">' +
      '<div class="bb-corner bb-corner--bl"></div>' +
      '<div class="bb-corner bb-corner--br"></div>' +
      '<div class="bb-ornament-label"></div></div>',
  },
  {
    name: 'ReadingProgress: default',
    svelte: SvelteReadingProgress,
    astro: AstroReadingProgress,
    props: {},
    html:
      '<div class="bb-reading-progress" aria-hidden="true">' +
      '<span class="bb-reading-progress__fill"></span></div>',
  },
];

for (const testCase of REMAINING) {
  test(`svelte adapter emits the contract markup: ${testCase.name}`, () => {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const { body } = render(testCase.svelte as any, { props: testCase.props as any });
    expect(normalise(body)).toBe(testCase.html);
  });

  test(`astro adapter emits the contract markup: ${testCase.name}`, async () => {
    const container = await experimental_AstroContainer.create();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const html = await container.renderToString(testCase.astro as any, {
      props: testCase.props,
    });
    expect(normalise(html)).toBe(testCase.html);
  });
}

test('Modal: a title mints an id and points aria-labelledby at it', () => {
  const { body } = render(SvelteModal, {
    props: { open: true, title: 'Delete timer', onClose: () => {} },
  });
  const html = normalise(body);
  const id = /<h3 class="bb-modal__title" id="([^"]+)">/.exec(html)?.[1];
  expect(id).toBeTruthy();
  expect(html).toContain(`aria-labelledby="${id}"`);
  expect(html).toContain('>Delete timer</h3>');
});

test('Modal: closed renders nothing at all', () => {
  const { body } = render(SvelteModal, { props: { open: false, onClose: () => {} } });
  expect(normalise(body)).toBe('');
});

test('SaveStatus: idle renders nothing', () => {
  const { body } = render(SvelteSaveStatus, { props: { state: 'idle' } });
  expect(normalise(body)).toBe('');
});

test('AreaSeries: fewer than two points draws no path', async () => {
  const SvelteAreaSeries = (await import('../svelte/AreaSeries.svelte')).default;
  const { body } = render(SvelteAreaSeries, {
    props: { values: [4], label: 'Chat volume' },
  });
  const html = normalise(body);
  expect(html).toContain('class="bb-area"');
  expect(html).not.toContain('NaN');
  expect(html).not.toContain('class="bb-area__dot"');
});

test('PageHero places optional art before the heading in both adapters', async () => {
  const art = '<i>Art</i>';
  const container = await experimental_AstroContainer.create();
  const astro = await container.renderToString(AstroPageHero, { props: { title: 'Learn' }, slots: { art } });
  const { body } = render(SveltePageHero, {
    props: { title: 'Learn', art: createRawSnippet(() => ({ render: () => art })) },
  });
  expect(normalise(astro)).toContain(art + '<h1');
  expect(normalise(body)).toBe(normalise(astro));
});

test('ErrorScene: carries no copy of its own', async () => {
  const SvelteErrorScene = (await import('../svelte/ErrorScene.svelte')).default;
  const { body } = render(SvelteErrorScene, {
    props: { status: 404, eyebrow: 'E', title: 'T', description: 'D' },
  });
  const html = normalise(body);
  expect(html).toContain('<h1 class="bb-error-scene__title" id="bb-error-title">T</h1>');
  expect(html).not.toContain('bagel');
  expect(html).not.toContain('Bagel');
});

test('ErrorScene: the mascot perches on the middle digit of any status', async () => {
  const SvelteErrorScene = (await import('../svelte/ErrorScene.svelte')).default;
  const { body } = render(SvelteErrorScene, {
    props: {
      status: 429,
      eyebrow: 'E',
      title: 'T',
      description: 'D',
      mascot: createRawSnippet(() => ({ render: () => '<i>M</i>' })),
    },
  });
  expect(normalise(body)).toContain(
    '<p class="bb-error-scene__code" aria-hidden="true">4<span class="bb-error-scene__perch">2<span class="bb-error-scene__mascot"><i>M</i></span></span>9</p>',
  );
});

import SvelteHeading from '../svelte/Heading.svelte';
import AstroHeading from '../astro/Heading.astro';
import SvelteText from '../svelte/Text.svelte';
import AstroText from '../astro/Text.astro';
import SvelteEyebrow from '../svelte/Eyebrow.svelte';
import AstroEyebrow from '../astro/Eyebrow.astro';
import SvelteLead from '../svelte/Lead.svelte';
import AstroLead from '../astro/Lead.astro';
import SvelteKbd from '../svelte/Kbd.svelte';
import AstroKbd from '../astro/Kbd.astro';
import SvelteCode from '../svelte/Code.svelte';
import AstroCode from '../astro/Code.astro';
import SvelteLabel from '../svelte/Label.svelte';
import AstroLabel from '../astro/Label.astro';
import SvelteVisuallyHidden from '../svelte/VisuallyHidden.svelte';
import AstroVisuallyHidden from '../astro/VisuallyHidden.astro';
import SvelteContainer from '../svelte/Container.svelte';
import AstroContainer from '../astro/Container.astro';
import SvelteSection from '../svelte/Section.svelte';
import AstroSection from '../astro/Section.astro';
import SvelteStack from '../svelte/Stack.svelte';
import AstroStack from '../astro/Stack.astro';
import SvelteCluster from '../svelte/Cluster.svelte';
import AstroCluster from '../astro/Cluster.astro';
import SvelteGrid from '../svelte/Grid.svelte';
import AstroGrid from '../astro/Grid.astro';
import SvelteDivider from '../svelte/Divider.svelte';
import AstroDivider from '../astro/Divider.astro';
import SvelteGlide from '../svelte/Glide.svelte';
import AstroGlide from '../astro/Glide.astro';
import SvelteHaloPanel from '../svelte/HaloPanel.svelte';
import AstroHaloPanel from '../astro/HaloPanel.astro';
import SvelteDonateCard from '../svelte/DonateCard.svelte';
import AstroDonateCard from '../astro/DonateCard.astro';
import SvelteStepCard from '../svelte/StepCard.svelte';
import AstroStepCard from '../astro/StepCard.astro';
import SvelteLinkRow from '../svelte/LinkRow.svelte';
import AstroLinkRow from '../astro/LinkRow.astro';
import SvelteSpacer from '../svelte/Spacer.svelte';
import AstroSpacer from '../astro/Spacer.astro';
import SvelteInput from '../svelte/Input.svelte';
import AstroInput from '../astro/Input.astro';
import SvelteTextarea from '../svelte/Textarea.svelte';
import AstroTextarea from '../astro/Textarea.astro';
import SvelteCheckbox from '../svelte/Checkbox.svelte';
import AstroCheckbox from '../astro/Checkbox.astro';
import SvelteIconButton from '../svelte/IconButton.svelte';
import AstroIconButton from '../astro/IconButton.astro';
import SvelteButtonLink from '../svelte/ButtonLink.svelte';
import AstroButtonLink from '../astro/ButtonLink.astro';
import SvelteTag from '../svelte/Tag.svelte';
import AstroTag from '../astro/Tag.astro';
import SvelteTooltip from '../svelte/Tooltip.svelte';
import AstroTooltip from '../astro/Tooltip.astro';
import SvelteTable from '../svelte/Table.svelte';
import AstroTable from '../astro/Table.astro';
import SvelteSkeleton from '../svelte/Skeleton.svelte';
import AstroSkeleton from '../astro/Skeleton.astro';
import SvelteSkeletonStack from '../svelte/SkeletonStack.svelte';
import AstroSkeletonStack from '../astro/SkeletonStack.astro';
import SvelteSegmentedControl from '../svelte/SegmentedControl.svelte';
import AstroSegmentedControl from '../astro/SegmentedControl.astro';
import SvelteRadioGroup from '../svelte/RadioGroup.svelte';
import AstroRadioGroup from '../astro/RadioGroup.astro';
import SvelteSectionNav from '../svelte/SectionNav.svelte';
import AstroSectionNav from '../astro/SectionNav.astro';
import SvelteScroller from '../svelte/Scroller.svelte';
import AstroScroller from '../astro/Scroller.astro';
import SvelteBackgroundOrbs from '../svelte/BackgroundOrbs.svelte';
import AstroBackgroundOrbs from '../astro/BackgroundOrbs.astro';
import SvelteAuroraBg from '../svelte/AuroraBg.svelte';
import AstroAuroraBg from '../astro/AuroraBg.astro';
import SvelteAreaSeries from '../svelte/AreaSeries.svelte';
import AstroAreaSeries from '../astro/AreaSeries.astro';
import SvelteNavGroup from '../svelte/NavGroup.svelte';
import AstroNavGroup from '../astro/NavGroup.astro';
import SvelteErrorScene from '../svelte/ErrorScene.svelte';
import AstroErrorScene from '../astro/ErrorScene.astro';

const PRIMITIVES: {
  name: string;
  svelte: unknown;
  astro: unknown;
  props: Record<string, unknown>;
  slot?: string;
  html: string;
}[] = [
{
    name: "Heading",
    svelte: SvelteHeading,
    astro: AstroHeading,
    props: {"level":1,"variant":"display"},
    slot: "Ship it",
    html: "<h1 class=\"bb-h bb-h--l1 bb-h--display\">Ship it</h1>",
  },
  {
    name: "Heading|card",
    svelte: SvelteHeading,
    astro: AstroHeading,
    props: {"level":4,"variant":"card"},
    slot: "Recent",
    html: "<h4 class=\"bb-h bb-h--l4 bb-h--card\">Recent</h4>",
  },
  {
    name: "Heading|as",
    svelte: SvelteHeading,
    astro: AstroHeading,
    props: {"level":2,"as":"p"},
    slot: "Not in the outline",
    html: "<p class=\"bb-h bb-h--l2\">Not in the outline</p>",
  },
  {
    name: "Text",
    svelte: SvelteText,
    astro: AstroText,
    props: {},
    slot: "Body copy.",
    html: "<p class=\"bb-text bb-text--md\">Body copy.</p>",
  },
  {
    name: "Text|toned",
    svelte: SvelteText,
    astro: AstroText,
    props: {"size":"sm","tone":"muted","mono":true,"as":"span"},
    slot: "12 ms",
    html: "<span class=\"bb-text bb-text--sm bb-text--muted bb-text--mono\">12 ms</span>",
  },
  {
    name: "Text|pale",
    svelte: SvelteText,
    astro: AstroText,
    props: {"size":"xs","tone":"pale","as":"span"},
    slot: "May 1",
    html: "<span class=\"bb-text bb-text--xs bb-text--pale\">May 1</span>",
  },
  {
    name: "Text|warning",
    svelte: SvelteText,
    astro: AstroText,
    props: {"size":"xs","tone":"warning","as":"small"},
    slot: "Billing pending",
    html: "<small class=\"bb-text bb-text--xs bb-text--warning\">Billing pending</small>",
  },
  {
    name: "Eyebrow",
    svelte: SvelteEyebrow,
    astro: AstroEyebrow,
    props: {},
    slot: "Live",
    html: "<span class=\"bb-eyebrow\">Live</span>",
  },
  {
    name: "Lead",
    svelte: SvelteLead,
    astro: AstroLead,
    props: {},
    slot: "One paragraph under the hero.",
    html: "<p class=\"bb-lead\">One paragraph under the hero.</p>",
  },
  {
    name: "Kbd",
    svelte: SvelteKbd,
    astro: AstroKbd,
    props: {},
    slot: "K",
    html: "<kbd class=\"bb-kbd\">K</kbd>",
  },
  {
    name: "Code",
    svelte: SvelteCode,
    astro: AstroCode,
    props: {},
    slot: "bun run check",
    html: "<code class=\"bb-code\">bun run check</code>",
  },
  {
    name: "Code|danger",
    svelte: SvelteCode,
    astro: AstroCode,
    props: {"tone":"danger"},
    slot: "!uptime",
    html: "<code class=\"bb-code bb-code--danger\">!uptime</code>",
  },
  {
    name: "Code|block",
    svelte: SvelteCode,
    astro: AstroCode,
    props: {"block":true},
    slot: "bun test",
    html: "<pre class=\"bb-code-block\"><code class=\"bb-code\">bun test</code></pre>",
  },
  {
    name: "Label",
    svelte: SvelteLabel,
    astro: AstroLabel,
    props: {"htmlFor":"cooldown"},
    slot: "Cooldown",
    html: "<label class=\"bb-label\" for=\"cooldown\">Cooldown</label>",
  },
  {
    name: "VisuallyHidden",
    svelte: SvelteVisuallyHidden,
    astro: AstroVisuallyHidden,
    props: {"focusable":true,"as":"a"},
    slot: "Skip to content",
    html: "<a class=\"bb-sr-only bb-sr-only--focusable\">Skip to content</a>",
  },
  {
    name: "Container",
    svelte: SvelteContainer,
    astro: AstroContainer,
    props: {"width":"narrow","flush":true},
    slot: "x",
    html: "<div class=\"bb-container bb-container--narrow bb-container--flush\">x</div>",
  },
  {
    name: "Section",
    svelte: SvelteSection,
    astro: AstroSection,
    props: {"size":"lg","anchor":true,"reveal":true},
    slot: "x",
    html: "<section class=\"bb-section bb-section--lg bb-section--anchor reveal-in\">x</section>",
  },
  {
    name: "Stack",
    svelte: SvelteStack,
    astro: AstroStack,
    props: {"gap":6,"align":"center","hideWhenInert":"reserve"},
    slot: "x",
    html: "<div class=\"bb-stack bb-stack--6 bb-stack--center bb-stack--reserve\">x</div>",
  },
  {
    name: "Cluster",
    svelte: SvelteCluster,
    astro: AstroCluster,
    props: {"gap":3,"justify":"between","nowrap":true},
    slot: "x",
    html: "<div class=\"bb-cluster bb-cluster--3 bb-cluster--between bb-cluster--nowrap\">x</div>",
  },
  {
    name: "Grid",
    svelte: SvelteGrid,
    astro: AstroGrid,
    props: {"min":"240px","gap":5},
    slot: "x",
    html: "<div class=\"bb-grid bb-grid--auto bb-grid--gap-5\" style=\"--grid-min: 240px;\">x</div>",
  },
  {
    name: "Grid|fixed",
    svelte: SvelteGrid,
    astro: AstroGrid,
    props: {"cols":3},
    slot: "x",
    html: "<div class=\"bb-grid bb-grid--3 bb-grid--gap-4\">x</div>",
  },
  {
    name: "Grid|stack md",
    svelte: SvelteGrid,
    astro: AstroGrid,
    props: {"cols":2,"gap":3,"stackAt":"md"},
    slot: "x",
    html: "<div class=\"bb-grid bb-grid--2 bb-grid--gap-3 bb-grid--stack-md\">x</div>",
  },
  {
    name: "Divider",
    svelte: SvelteDivider,
    astro: AstroDivider,
    props: {},
    html: "<hr class=\"bb-divider\">",
  },
  {
    name: "Divider|vertical",
    svelte: SvelteDivider,
    astro: AstroDivider,
    props: {"vertical":true,"fade":true},
    html: "<span class=\"bb-divider bb-divider--v bb-divider--fade\" aria-hidden=\"true\"></span>",
  },
  {
    name: "Glide",
    svelte: SvelteGlide,
    astro: AstroGlide,
    props: {},
    html: "<span class=\"bb-glide\" aria-hidden=\"true\"></span>",
  },
  {
    name: "Glide|shown",
    svelte: SvelteGlide,
    astro: AstroGlide,
    props: {"shown":true},
    html: "<span class=\"bb-glide is-shown\" aria-hidden=\"true\"></span>",
  },
  {
    name: "HaloPanel",
    svelte: SvelteHaloPanel,
    astro: AstroHaloPanel,
    props: {},
    slot: "x",
    html: "<div class=\"bb-halo-panel\"><span class=\"bb-halo-panel__halo\" aria-hidden=\"true\"></span>x</div>",
  },
  {
    name: "HaloPanel|green link",
    svelte: SvelteHaloPanel,
    astro: AstroHaloPanel,
    props: {"tone":"green","href":"/x","class":"tile"},
    slot: "x",
    html: "<a class=\"bb-halo-panel bb-halo-panel--green tile\" href=\"/x\"><span class=\"bb-halo-panel__halo\" aria-hidden=\"true\"></span>x</a>",
  },
  {
    name: "DonateCard",
    svelte: SvelteDonateCard,
    astro: AstroDonateCard,
    props: {"label":"L","title":"T","text":"X","cta":"C","href":"/k","note":"N","class":"d"},
    slot: "x",
    html: "<section class=\"bb-donate-card d\"><div class=\"bb-donate-card__crowd\" aria-hidden=\"true\">x</div><span class=\"bb-donate-card__label\"><bb-fit>L</bb-fit></span><h2 class=\"bb-donate-card__title\"><bb-fit mode=\"block\">T</bb-fit></h2><p class=\"bb-donate-card__text\"><bb-fit mode=\"block\">X</bb-fit></p><a class=\"bb-btn bb-btn--primary bb-donate-card__cta\" href=\"/k\" target=\"_blank\" rel=\"noopener noreferrer\"><i class=\"bb-btn__mark\" aria-hidden=\"true\"></i><span class=\"bb-btn__content\"><bb-fit>C</bb-fit></span></a><span class=\"bb-donate-card__note\"><bb-fit>N</bb-fit></span></section>",
  },
  {
    name: "StepCard",
    svelte: SvelteStepCard,
    astro: AstroStepCard,
    props: {"index":3,"title":"Go"},
    slot: "x",
    html: "<li><div class=\"bb-card bb-card--hover bb-step-card\"><div class=\"bb-card-atmo\" aria-hidden=\"true\"><span class=\"bb-card-atmo__ring\"></span><span class=\"bb-card-atmo__sheen\"></span></div><span class=\"bb-eyebrow\" aria-hidden=\"true\">03</span><h3 class=\"bb-h bb-h--l5 bb-step-card__title\"><bb-fit mode=\"block\">Go</bb-fit></h3><p class=\"bb-text bb-text--sm bb-text--muted bb-step-card__body\"><bb-fit mode=\"block\">x</bb-fit></p></div></li>",
  },
  {
    name: 'LinkRow: multiline',
    svelte: SvelteLinkRow,
    astro: AstroLinkRow,
    props: { multiline: true, links: [{ href: '/a', label: 'Reference' }] },
    html: '<nav class="bb-link-row"><ul class="bb-link-row__list"><li><a class="bb-link bb-link--quiet" href="/a">Reference</a></li></ul></nav>',
  },
  {
    name: "LinkRow",
    svelte: SvelteLinkRow,
    astro: AstroLinkRow,
    props: {"title":"See also","links":[{"href":"https://b.test","label":"B","external":true}]},
    html: "<nav class=\"bb-link-row\" aria-label=\"See also\"><h2 class=\"bb-h bb-h--l5 bb-link-row__title\"><bb-fit>See also</bb-fit></h2><ul class=\"bb-link-row__list\"><li><a class=\"bb-text-link\" href=\"https://b.test\" aria-label=\"B\" target=\"_blank\" rel=\"noopener noreferrer\"><bb-fit class=\"bb-text-link__mask\" aria-hidden=\"true\"><span class=\"bb-text-link__row bb-text-link__row--rest\"><span class=\"bb-text-link__glyph\" style=\"--gi: 0;\">B</span></span><span class=\"bb-text-link__row bb-text-link__row--over\"><span class=\"bb-text-link__glyph\" style=\"--gi: 0;\">B</span></span></bb-fit></a></li></ul></nav>",
  },
  {
    name: "Spacer",
    svelte: SvelteSpacer,
    astro: AstroSpacer,
    props: {"grow":true},
    html: "<span class=\"bb-spacer bb-spacer--grow\" aria-hidden=\"true\"></span>",
  },
  {
    name: "Input",
    svelte: SvelteInput,
    astro: AstroInput,
    props: {"type":"email","invalid":true,"name":"email","placeholder":"you@example.com"},
    html: "<span class=\"bb-input bb-input--invalid\"><input type=\"email\" value name=\"email\" placeholder=\"you@example.com\"></span>",
  },
  {
    name: "Textarea",
    svelte: SvelteTextarea,
    astro: AstroTextarea,
    props: {"rows":4,"name":"body","value":"hi"},
    html: "<span class=\"bb-input bb-input--area\"><textarea rows=\"4\" name=\"body\">hi</textarea></span>",
  },
  {
    name: "Checkbox",
    svelte: SvelteCheckbox,
    astro: AstroCheckbox,
    props: {"checked":true,"name":"optin"},
    slot: "Email me",
    html: "<label class=\"bb-check\"><input type=\"checkbox\" class=\"bb-check__input\" checked name=\"optin\"><span class=\"bb-check__box\" aria-hidden=\"true\"></span><span class=\"bb-check__label\">Email me</span></label>",
  },
  {
    name: "IconButton",
    svelte: SvelteIconButton,
    astro: AstroIconButton,
    props: {"label":"Close","tooltip":true},
    slot: "<svg></svg>",
    html: "<span class=\"bb-tooltip\"><button class=\"bb-btn bb-btn--icon\" type=\"button\" aria-label=\"Close\"><span class=\"bb-btn__content\"><svg></svg></span></button><span class=\"bb-tooltip__bubble\" aria-hidden=\"true\">Close</span></span>",
  },
  {
    name: "IconButton|plain",
    svelte: SvelteIconButton,
    astro: AstroIconButton,
    props: {"label":"Close","size":"sm"},
    slot: "<svg></svg>",
    html: "<button class=\"bb-btn bb-btn--icon bb-btn--sm\" type=\"button\" aria-label=\"Close\"><span class=\"bb-btn__content\"><svg></svg></span></button>",
  },
  {
    name: "ButtonLink",
    svelte: SvelteButtonLink,
    astro: AstroButtonLink,
    props: {"href":"/pricing","variant":"secondary","tone":"success"},
    slot: "Go",
    html: "<a class=\"bb-btn bb-btn--go\" href=\"/pricing\"><i class=\"bb-btn__mark\" aria-hidden=\"true\"></i><span class=\"bb-btn__content\">Go</span></a>",
  },
  {
    name: "Tag",
    svelte: SvelteTag,
    astro: AstroTag,
    props: {"tone":"live","mark":"solid","sweep":true,"status":true},
    slot: "Live",
    html: "<span class=\"bb-tag bb-tag--live\" role=\"status\"><i class=\"bb-mark\" aria-hidden=\"true\"></i>Live<i class=\"bb-sweep\" aria-hidden=\"true\"></i></span>",
  },
  {
    name: "Tooltip",
    svelte: SvelteTooltip,
    astro: AstroTooltip,
    props: {"text":"Copy","id":"tt-1"},
    slot: "<button></button>",
    html: "<span class=\"bb-tooltip\"><button></button><span class=\"bb-tooltip__bubble\" id=\"tt-1\" role=\"tooltip\">Copy</span></span>",
  },
  {
    name: "Table",
    svelte: SvelteTable,
    astro: AstroTable,
    props: {"label":"Counters","zebra":true},
    slot: "<tbody><tr><td>1</td></tr></tbody>",
    html: "<div class=\"bb-tbl-wrap\" role=\"region\" aria-label=\"Counters\" tabindex=\"0\"><table class=\"bb-tbl bb-tbl--zebra\"><tbody><tr><td>1</td></tr></tbody></table></div>",
  },
  {
    name: "Skeleton",
    svelte: SvelteSkeleton,
    astro: AstroSkeleton,
    props: {"variant":"text","lines":3},
    html: "<span class=\"bb-skel-lines\" style=\"--skel-w:100%;\"><span class=\"bb-skel bb-skel--text\" style=\"--skel-w:100%;\"></span><span class=\"bb-skel bb-skel--text\" style=\"--skel-w:100%;\"></span><span class=\"bb-skel bb-skel--text\" style=\"--skel-w:60%;\"></span></span>",
  },
  {
    name: "Skeleton|block",
    svelte: SvelteSkeleton,
    astro: AstroSkeleton,
    props: {"variant":"block","height":"260px"},
    html: "<span class=\"bb-skel bb-skel--block\" style=\"--skel-h:260px;\"></span>",
  },
  {
    name: "SkeletonStack",
    svelte: SvelteSkeletonStack,
    astro: AstroSkeletonStack,
    props: {"rows":2,"height":"80px","columns":2},
    html: "<div class=\"bb-skel-stack bb-skel-stack--grid\" aria-hidden=\"true\"><span class=\"bb-skel bb-skel--block\" style=\"--skel-h:80px;\"></span><span class=\"bb-skel bb-skel--block\" style=\"--skel-h:80px;\"></span></div>",
  },
  {
    name: "SegmentedControl",
    svelte: SvelteSegmentedControl,
    astro: AstroSegmentedControl,
    props: {"options":["All","Live"],"value":"Live"},
    html: "<div class=\"bb-tabs bb-tabs--wrap\" role=\"radiogroup\" aria-label=\"Filter\"><span class=\"bb-glide\" aria-hidden=\"true\"></span><button type=\"button\" class=\"bb-tab \" role=\"radio\" aria-checked=\"false\" tabindex=\"-1\" value=\"All\"><bb-fit>All</bb-fit></button><button type=\"button\" class=\"bb-tab is-active\" role=\"radio\" aria-checked=\"true\" tabindex=\"0\" value=\"Live\"><bb-fit>Live</bb-fit></button></div>",
  },
  {
    name: "RadioGroup",
    svelte: SvelteRadioGroup,
    astro: AstroRadioGroup,
    props: {"name":"tier","options":[{"value":"a","label":"A"}],"value":"a"},
    html: "<div class=\"bb-tabs bb-tabs--wrap\" role=\"radiogroup\" aria-label=\"Options\"><span class=\"bb-glide\" aria-hidden=\"true\"></span><label class=\"bb-tab is-active\"><input class=\"bb-tab__input\" type=\"radio\" name=\"tier\" value=\"a\" checked> A</label></div>",
  },
  {
    name: "SectionNav",
    svelte: SvelteSectionNav,
    astro: AstroSectionNav,
    props: {"label":"Sections","items":[{"href":"#a","label":"A","count":2}]},
    html: "<div class=\"bb-tabs-host\"><nav class=\"bb-tabs bb-tabs--auto\" aria-label=\"Sections\" data-lenis-prevent><span class=\"bb-glide\" aria-hidden=\"true\"></span><a class=\"bb-tab\" href=\"#a\">A<span class=\"bb-tab__count\">2</span></a></nav></div>",
  },
  {
    name: "SectionNav|vertical",
    svelte: SvelteSectionNav,
    astro: AstroSectionNav,
    props: {"label":"Sections","items":[{"href":"#a","label":"A"}],"orientation":"vertical"},
    html: "<div class=\"bb-tabs-host\"><nav class=\"bb-tabs bb-tabs--vertical\" aria-label=\"Sections\" data-lenis-prevent><span class=\"bb-glide\" aria-hidden=\"true\"></span><a class=\"bb-tab\" href=\"#a\">A</a></nav></div>",
  },
  {
    name: "Scroller",
    svelte: SvelteScroller,
    astro: AstroScroller,
    props: {"maxHeight":"208px","fill":true},
    slot: "x",
    html: "<div class=\"bb-scroller bb-scroller--fill bb-scroll\" style=\"max-height:208px\">x</div>",
  },
  {
    name: "BackgroundOrbs",
    svelte: SvelteBackgroundOrbs,
    astro: AstroBackgroundOrbs,
    props: {},
    html: "<div class=\"bb-orb bb-orb--fixed bb-orb--wash-green bb-bg-orb\"></div><div class=\"bb-orb bb-orb--fixed bb-orb--wash-tan bb-bg-orb bb-bg-orb--two\"></div>",
  },
  {
    name: "AuroraBg",
    svelte: SvelteAuroraBg,
    astro: AstroAuroraBg,
    props: {},
    html: "<div class=\"bb-aurora\" aria-hidden=\"true\"><span class=\"bb-orb bb-orb--aurora-green bb-orb--drift-1 bb-aurora__o1\"></span><span class=\"bb-orb bb-orb--aurora-tan bb-orb--drift-2 bb-aurora__o2\"></span><span class=\"bb-orb bb-orb--aurora-green-soft bb-orb--drift-3 bb-aurora__o3\"></span></div>",
  },
  {
    name: "AreaSeries",
    svelte: SvelteAreaSeries,
    astro: AstroAreaSeries,
    props: {"values":[1,4,2],"label":"Chat volume","uid":"p","ticks":[1]},
    html: "<div class=\"bb-area\" style=\"height: 178px\" role=\"slider\" aria-label=\"Chat volume\" tabindex=\"0\" aria-orientation=\"horizontal\" aria-readonly=\"true\" aria-valuemin=\"0\" aria-valuemax=\"2\" aria-valuenow=\"2\" aria-valuetext=\"2\"><svg class=\"bb-area__svg\" viewBox=\"0 0 640 178\" preserveAspectRatio=\"none\" aria-hidden=\"true\" focusable=\"false\"><defs><linearGradient id=\"bb-area-fill-p\" x1=\"0\" y1=\"0\" x2=\"0\" y2=\"1\"><stop offset=\"0%\" stop-color=\"var(--bb-green-glow)\" stop-opacity=\"0.3\"></stop><stop offset=\"100%\" stop-color=\"var(--bb-green-glow)\" stop-opacity=\"0.02\"></stop></linearGradient></defs><line x1=\"0\" y1=\"44\" x2=\"640\" y2=\"44\" class=\"bb-area__grid\"></line><line x1=\"0\" y1=\"94\" x2=\"640\" y2=\"94\" class=\"bb-area__grid\"></line><line x1=\"0\" y1=\"144\" x2=\"640\" y2=\"144\" class=\"bb-area__grid bb-area__grid--base\"></line><path d=\"M0,111 L320,12 L640,78 L640,144 L0,144 Z\" fill=\"url(#bb-area-fill-p)\"></path><path d=\"M0,111 L320,12 L640,78\" class=\"bb-area__line\"></path><g class=\"bb-area__ticks\"><line x1=\"320\" y1=\"150\" x2=\"320\" y2=\"160\"></line></g></svg><span class=\"bb-area__dot\" style=\"left: 100%; top: 43.82%\"></span></div>",
  },
  {
    name: "NavGroup",
    svelte: SvelteNavGroup,
    astro: AstroNavGroup,
    props: {"label":"Boards","items":[{"href":"/a","label":"A","count":3}]},
    html: "<div class=\"bb-nav-group__label\">Boards</div><nav class=\"bb-nav-group\"><a class=\"bb-nav-link bb-nav-link--block\" href=\"/a\"><span class=\"bb-nav-group__index\">01</span><span class=\"bb-nav-link__label\">A</span><span class=\"bb-nav-group__count\">3</span></a></nav>",
  },
  {
    name: "ErrorScene",
    svelte: SvelteErrorScene,
    astro: AstroErrorScene,
    props: {"status":404,"eyebrow":"Not found","title":"T","description":"D","aside":"A"},
    html: "<main class=\"bb-error-scene\" aria-labelledby=\"bb-error-title\"><div class=\"bb-light-field bb-light-field--bleed\" aria-hidden=\"true\"></div><div class=\"bb-error-scene__orbs\" aria-hidden=\"true\"><span class=\"bb-orb bb-orb--halo bb-orb--green bb-error-scene__orb\"><i class=\"bb-orb__pulse\"></i></span><span class=\"bb-orb bb-orb--halo bb-orb--tan bb-error-scene__orb bb-error-scene__orb--two\"><i class=\"bb-orb__pulse\"></i></span></div><div class=\"bb-error-scene__content\"><p class=\"bb-error-scene__eyebrow\"><span>404</span> · Not found</p><p class=\"bb-error-scene__code\" aria-hidden=\"true\">4<span class=\"bb-error-scene__perch\">0</span>4</p><h1 class=\"bb-error-scene__title\" id=\"bb-error-title\">T</h1><p class=\"bb-error-scene__desc\">D</p><p class=\"bb-error-scene__aside\">A</p></div></main>",
  },
];

for (const primitive of PRIMITIVES) {
  test(`${primitive.name}: svelte adapter emits the contract markup`, () => {
    const props = { ...primitive.props } as Record<string, unknown>;
    if (primitive.slot !== undefined) {
      props.children = createRawSnippet(() => ({ render: () => primitive.slot as string }));
    }
    const { body } = render(primitive.svelte as never, { props: props as never });
    expect(normalise(body)).toBe(primitive.html);
  });

  test(`${primitive.name}: astro adapter emits the contract markup`, async () => {
    const container = await experimental_AstroContainer.create();
    const html = await container.renderToString(primitive.astro as never, {
      props: primitive.props as never,
      ...(primitive.slot === undefined ? {} : { slots: { default: primitive.slot } }),
    });
    expect(normalise(html)).toBe(primitive.html);
  });
}

test('bare-element rules live only in the opt-in base.css, in bb.base', async () => {
  const strip = (css: string) => css.replace(/\/\*[\s\S]*?\*\//g, '');
  const base = strip(await Bun.file(new URL('../styles/base.css', import.meta.url)).text());
  const layered = base.slice(base.indexOf('@layer bb.base {'));
  for (const selector of ['h1 {', 'p {', 'small {', 'code, pre, kbd, samp {']) {
    expect(layered).toContain(selector);
  }
  const typography = strip(
    await Bun.file(new URL('../styles/elements/typography.css', import.meta.url)).text(),
  );
  expect(typography).not.toContain('@layer bb.base');
  expect(typography).not.toMatch(/^\s{4}(h[1-6]|p|small|code|kbd)\s*[,{]/m);
});

test('chat preview: both adapters emit the contract markup', async () => {
  const props = { title: '#your_channel', label: 'Chat', kind: 'chat' };
  const container = await experimental_AstroContainer.create();
  const svelte = normalise(render(SvelteChatPreview, { props }).body);
  const astro = normalise(await container.renderToString(AstroChatPreview, { props }));

  expect(svelte).toContain('<div class="bb-chat" role="img" aria-label="Chat">');
  expect(svelte).toContain('<span class="bb-chat__title">#your_channel</span><b class="bb-chat__kind">chat</b>');
  expect(astro).toBe(svelte);
});

test('chat preview: astro adapter passes extra attributes to the root', async () => {
  const props = { title: 'Rehearsal', class: 'bb-chat--fixed', 'data-chat': '', 'aria-live': 'polite' as const };
  const container = await experimental_AstroContainer.create();
  const astro = normalise(await container.renderToString(AstroChatPreview, { props }));

  expect(astro).toContain('<div class="bb-chat bb-chat--fixed" role="group" data-chat aria-live="polite">');
});

test('DonateCard compact: both adapters use the landing panel and omit long copy', async () => {
  const props = { compact: true, title: 'Support your streamer’s bot.', cta: 'Support on Ko-fi', href: '/k', text: 'Long donation explanation', note: 'Donation note' };
  const container = await experimental_AstroContainer.create();
  const svelte = normalise(render(SvelteDonateCard, { props }).body);
  const astro = normalise(await container.renderToString(AstroDonateCard, { props }));

  expect(astro).toBe(svelte);
  expect(svelte).toContain('bb-halo-panel bb-halo-panel--green bb-donate-card__panel');
  expect(svelte).toContain('bb-btn--primary');
  expect(svelte).toContain('Support your streamer’s bot.');
  expect(svelte).not.toContain('Long donation explanation');
  expect(svelte).not.toContain('Donation note');
});
