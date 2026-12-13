// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import AlertBanner from '../svelte/AlertBanner.svelte';
import Bolota from '../svelte/Bolota.svelte';
import Button from '../svelte/Button.svelte';
import ButtonLink from '../svelte/ButtonLink.svelte';
import Card from '../svelte/Card.svelte';
import Cluster from '../svelte/Cluster.svelte';
import Code from '../svelte/Code.svelte';
import CopySurface from '../svelte/CopySurface.svelte';
import Cursor from '../svelte/Cursor.svelte';
import DonateCard from '../svelte/DonateCard.svelte';
import EmptyState from '../svelte/EmptyState.svelte';
import Glide from '../svelte/Glide.svelte';
import Icon from '../svelte/Icon.svelte';
import Label from '../svelte/Label.svelte';
import Lead from '../svelte/Lead.svelte';
import LightField from '../svelte/LightField.svelte';
import LinkRow from '../svelte/LinkRow.svelte';
import Mark from '../svelte/Mark.svelte';
import NavLink from '../svelte/NavLink.svelte';
import Pager from '../svelte/Pager.svelte';
import ReadingProgress from '../svelte/ReadingProgress.svelte';
import SearchInput from '../svelte/SearchInput.svelte';
import SegmentedControl from '../svelte/SegmentedControl.svelte';
import Tag from '../svelte/Tag.svelte';
import Text from '../svelte/Text.svelte';
import TextLink from '../svelte/TextLink.svelte';
import VisuallyHidden from '../svelte/VisuallyHidden.svelte';
import BackgroundOrbs from '../svelte/BackgroundOrbs.svelte';
import CardAtmosphere from '../svelte/CardAtmosphere.svelte';
import CardHead from '../svelte/CardHead.svelte';
import Table from '../svelte/Table.svelte';
import { CASES as SHELL } from './pr10-cases';

export type Props = Record<string, unknown>;

export interface TwinCase {
  name: string;
  template: string;
  component?: unknown;
  props?: Props;
  attrs?: Record<string, string>;
  slots?: Record<string, string>;
  go?: Props;
  markup?: string;
  bolota?: boolean;
}

const RAW_KEYS = new Set(['attrs', 'fields']);

const capital = (key: string): string => key.charAt(0).toUpperCase() + key.slice(1);

function goValue(value: unknown, raw = false): unknown {
  if (Array.isArray(value)) return value.map((item) => goValue(item, raw));
  if (value === null || typeof value !== 'object') return value;
  const out: Record<string, unknown> = {};
  for (const [key, inner] of Object.entries(value)) {
    out[raw ? key : capital(key)] = goValue(inner, raw || RAW_KEYS.has(key));
  }
  return out;
}

export function goProps(kase: TwinCase): Record<string, unknown> {
  const props = goValue(kase.go ?? kase.props ?? {}) as Record<string, unknown>;
  return kase.attrs ? { ...props, Attrs: kase.attrs } : props;
}

export function goSlots(kase: TwinCase): Record<string, string> {
  return Object.fromEntries(
    Object.entries(kase.slots ?? {}).map(([name, html]) => [name === 'default' ? 'Content' : capital(name), html]),
  );
}

const shell = (name: string, template: string, extra: Props = {}): TwinCase => {
  const found = SHELL.find((entry) => entry.name === name);
  if (!found) throw new Error(`pr10 case ${name} is missing`);
  return { name: `shell-${name}`, template, component: found.svelte, props: { ...found.props, ...extra } };
};

const ORB_GREEN =
  '<div class="bb-orb bb-orb--halo bb-orb--green orb orb--green"><i class="bb-orb__pulse"></i></div>';
const ORB_TAN = '<div class="bb-orb bb-orb--halo bb-orb--tan orb orb-2"><i class="bb-orb__pulse"></i></div>';

const GREEN = { head: '#62a593', eye: '#111113' };
const TAN = { head: '#eadbbd', eye: '#111113' };

export const CASES: TwinCase[] = [
  { name: 'card-plain', template: 'card', component: Card, props: { class: 'lb-board' }, slots: { default: '<p>Body</p>' } },
  {
    name: 'card-accent-raised',
    template: 'card',
    component: Card,
    props: { class: 'qp-spot__card', tone: 'accent', raised: true },
    slots: { default: '<p>Body</p>' },
  },
  { name: 'card-flush', template: 'card', component: Card, props: { flush: true }, slots: { default: '<p>Body</p>' } },
  {
    name: 'card-atmo-label',
    template: 'card',
    component: Card,
    props: { atmo: true, label: 'Live', glass: true, hover: true, stat: true, sheen: true },
    slots: { default: '<p>Body</p>' },
  },
  {
    name: 'card-band',
    template: 'card',
    component: Card,
    props: { atmo: true, label: 'Live', tone: 'gold', dashed: true },
    slots: { default: '<p>Body</p>', band: '<b>Band</b>' },
  },

  { name: 'card-atmosphere', template: 'card_atmosphere', component: CardAtmosphere },

  { name: 'card-head-default', template: 'card_head', component: CardHead, props: { title: 'History' } },
  {
    name: 'card-head-level-actions',
    template: 'card_head',
    component: CardHead,
    props: { title: 'History', headingLevel: 2 },
    slots: { actions: '<button>Clear</button>' },
  },

  { name: 'table-default', template: 'table', component: Table, props: { label: 'Winners' }, slots: { default: '<tbody></tbody>' } },
  {
    name: 'table-flags-width',
    template: 'table',
    component: Table,
    props: { label: 'Winners', zebra: true, compact: true, roomy: true, minWidth: '40rem', class: 'x' },
    attrs: { id: 'wins' },
    slots: { default: '<tbody></tbody>' },
  },

  { name: 'alert-warning-flush', template: 'alert_banner', component: AlertBanner, props: { tone: 'warning', flush: true }, slots: { default: 'Degraded' } },
  { name: 'alert-info-status', template: 'alert_banner', component: AlertBanner, props: { tone: 'info', role: 'status', flush: true }, slots: { default: 'Paused' } },
  { name: 'alert-danger-default', template: 'alert_banner', component: AlertBanner, slots: { default: 'Signed out' } },
  {
    name: 'alert-callout-top',
    template: 'alert_banner',
    component: AlertBanner,
    props: { tone: 'success', variant: 'callout', placement: 'top', row: 2, stack: true, strong: true, class: 'x' },
    slots: { default: 'Saved' },
  },

  { name: 'light-field-default', template: 'light_field', component: LightField, go: { warmth: 0.7 } },
  { name: 'light-field-bleed', template: 'light_field', component: LightField, props: { class: 'bb-light-field--bleed' }, go: { class: 'bb-light-field--bleed', warmth: 0.7 } },

  { name: 'orb-green', template: 'orb', markup: ORB_GREEN, go: { tone: 'green', class: 'orb orb--green' } },
  { name: 'orb-tan', template: 'orb', markup: ORB_TAN, go: { tone: 'tan', class: 'orb orb-2' } },
  { name: 'background-orbs', template: 'background_orbs', component: BackgroundOrbs },

  {
    name: 'donate-card-full',
    template: 'donate_card',
    component: DonateCard,
    props: { class: 'st-donate', label: 'Support', title: 'Feed the bot', text: 'Keeps it running.', cta: 'Donate', href: 'https://ko-fi.example.test/x', note: 'Thank you' },
    slots: { default: '<span style="--s: 64px">face</span>' },
  },
  {
    name: 'donate-card-compact',
    template: 'donate_card',
    component: DonateCard,
    props: { compact: true, title: 'Support the bot', cta: 'Donate', href: 'https://ko-fi.example.test/x' },
    slots: { default: '<span style="--s: 104px">face</span>' },
  },

  { name: 'button-link-twitch', template: 'button_link', component: ButtonLink, props: { variant: 'twitch', href: '/auth/login', class: 'cta' }, attrs: { 'data-sveltekit-reload': '' }, slots: { default: '<bb-fit>Log in</bb-fit>' } },
  { name: 'button-link-secondary', template: 'button_link', component: ButtonLink, props: { variant: 'secondary', href: 'https://itsbagelbot.com', class: 'cta' }, slots: { default: 'Back' } },
  { name: 'button-link-disabled', template: 'button_link', component: ButtonLink, props: { variant: 'secondary', href: '/p?page=0', disabled: true }, slots: { default: 'Previous' } },
  { name: 'button-link-small-success', template: 'button_link', component: ButtonLink, props: { size: 'sm', tone: 'success', block: true, done: true, href: '/x' }, attrs: { target: '_blank', rel: 'noopener noreferrer' }, slots: { default: 'Go' } },

  { name: 'button-ghost-pressed', template: 'button', component: Button, props: { variant: 'ghost', block: true, pressed: true, class: 'mod' }, slots: { default: '<span>Mod</span>' } },
  { name: 'button-disabled', template: 'button', component: Button, props: { variant: 'ghost', block: true, pressed: false, disabled: true, class: 'mod' }, slots: { default: '<span>Mod</span>' } },
  { name: 'button-busy-submit', template: 'button', component: Button, props: { type: 'submit', busy: true, tone: 'danger', size: 'sm' }, slots: { default: 'Save' } },

  {
    name: 'segmented-strings',
    template: 'segmented_control',
    component: SegmentedControl,
    props: { options: ['Messages', 'Events'], value: 'Messages', label: 'Rank by' },
  },
  {
    name: 'segmented-counts',
    template: 'segmented_control',
    component: SegmentedControl,
    props: {
      options: [
        { value: 'all', label: 'All', count: 12 },
        { value: 'builtin', label: 'Built-in', count: 4, attrs: { 'data-filter': 'builtin' } },
      ],
      value: 'all',
      label: 'Source',
      even: true,
      class: 'x',
    },
  },
  { name: 'segmented-unknown-value', template: 'segmented_control', component: SegmentedControl, props: { options: ['A', 'B'], value: 'Z', label: 'Pick' } },

  {
    name: 'search-leaderboard',
    template: 'search_input',
    component: SearchInput,
    props: { fill: true, tall: true, value: '', placeholder: 'Search viewers', clearLabel: 'Clear' },
    attrs: { name: 'q', maxlength: '64', autocomplete: 'off', enterkeyhint: 'search', 'aria-label': 'Search' },
  },
  {
    name: 'search-with-value',
    template: 'search_input',
    component: SearchInput,
    props: { fill: true, tall: true, value: 'abc "q"', placeholder: 'Search viewers', clearLabel: 'Clear' },
    attrs: { name: 'q', 'aria-label': 'Search' },
  },
  { name: 'search-commands', template: 'search_input', component: SearchInput, props: { fill: true, value: '', placeholder: 'Search commands', clearLabel: 'Clear', class: 'x' } },

  {
    name: 'pager-fixed',
    template: 'pager',
    component: Pager,
    props: { fixed: true, fit: true, label: 'Page 2 of 5', prevHref: '/b?page=1', nextHref: '/b?page=3', hasPrev: true, hasNext: true, prevLabel: 'Previous', nextLabel: 'Next', navLabel: 'Pagination' },
    go: { fixed: true, fit: true, label: 'Page 2 of 5', prevHref: '/b?page=1', nextHref: '/b?page=3', prevLabel: 'Previous', nextLabel: 'Next', navLabel: 'Pagination' },
  },
  {
    name: 'pager-first-plain',
    template: 'pager',
    component: Pager,
    props: { label: 'Page 1 of 1', prevHref: '/b?page=0', nextHref: '/b?page=2', hasPrev: false, hasNext: false, prevLabel: 'Previous', nextLabel: 'Next', navLabel: 'Pagination' },
    go: { label: 'Page 1 of 1', prevHref: '/b?page=0', nextHref: '/b?page=2', prevDisabled: true, nextDisabled: true, prevLabel: 'Previous', nextLabel: 'Next', navLabel: 'Pagination' },
  },

  {
    name: 'text-link-arrow-go',
    template: 'text_link',
    component: TextLink,
    props: { variant: 'arrow', tone: 'go', href: '/c', label: 'Visit' },
    slots: { default: '<bb-fit>Visit</bb-fit>' },
  },
  { name: 'text-link-roll-fit-external', template: 'text_link', component: TextLink, props: { href: 'https://x.example.test', label: 'Docs ☕', external: true, fit: true } },
  { name: 'text-link-quiet-icon-current', template: 'text_link', component: TextLink, props: { variant: 'quiet', href: '/q', label: 'Quiet', icon: 'check', current: true, touch: true } },

  {
    name: 'link-row',
    template: 'link_row',
    component: LinkRow,
    props: {
      title: 'About',
      class: 'qp-about__links',
      links: [
        { href: '/a', label: 'Docs' },
        { href: 'https://x.example.test', label: 'Site', external: true },
      ],
    },
  },
  { name: 'link-row-multiline', template: 'link_row', component: LinkRow, props: { multiline: true, links: [{ href: '/a', label: 'Reference' }] } },
  { name: 'link-row-untitled', template: 'link_row', component: LinkRow, props: { links: [{ href: '/a', label: 'Docs' }] } },

  {
    name: 'copy-card',
    template: 'copy_surface',
    component: CopySurface,
    props: { text: 'BAGEL', label: 'Creator code', hint: 'Click', copiedLabel: 'Copied', flashMs: 1800, announce: 'Copied BAGEL' },
    attrs: { title: 'Copy' },
  },
  {
    name: 'copy-row',
    template: 'copy_surface',
    component: CopySurface,
    props: { variant: 'row', text: '!hello', hint: '', copiedLabel: 'Copied', flashMs: 1800, announce: 'Copied !hello' },
    slots: { default: '<span>row</span>' },
  },
  { name: 'copy-well', template: 'copy_surface', component: CopySurface, props: { variant: 'well', text: 'x', hint: 'Copy', copiedLabel: 'Copied', legacyFallback: true } },
  { name: 'copy-chip', template: 'copy_surface', component: CopySurface, props: { variant: 'chip', text: 'x', hint: 'Copy', copiedLabel: 'Copied' } },

  { name: 'code-success', template: 'code', component: Code, props: { tone: 'success' }, slots: { default: '!hello' } },
  { name: 'code-block-wrap', template: 'code', component: Code, props: { block: true, wrap: true, maxHeight: '12rem', class: 'x' }, slots: { default: 'a\nb' } },

  { name: 'tag-bare', template: 'tag', component: Tag, props: { tone: 'bare' }, slots: { default: 'mod' } },
  { name: 'tag-bare-title', template: 'tag', component: Tag, props: { tone: 'bare' }, attrs: { title: 'Cooldown 5s' }, slots: { default: '<span>5s</span>' } },
  { name: 'tag-live-mark-sweep', template: 'tag', component: Tag, props: { tone: 'live', mark: 'solid', sweep: true }, slots: { default: 'Live only' } },
  { name: 'tag-status-flags', template: 'tag', component: Tag, props: { status: true, literal: true, contain: true, mark: 'hollow', class: 'x' }, slots: { default: 'x' } },

  { name: 'label-mono-span', template: 'label', component: Label, props: { mono: true, as: 'span' }, slots: { default: '12' } },
  { name: 'label-for', template: 'label', component: Label, props: { htmlFor: 'f' }, slots: { default: 'Name' } },

  { name: 'text-default', template: 'text', component: Text, slots: { default: 'Hello' } },
  { name: 'text-muted-sm', template: 'text', component: Text, props: { size: 'sm', tone: 'muted' }, slots: { default: 'Hello' } },
  { name: 'text-span-mono', template: 'text', component: Text, props: { as: 'span', size: 'xs', tone: 'muted', mono: true, truncate: true, class: 'x' }, slots: { default: '!a !b' } },
  { name: 'text-lede', template: 'text', component: Text, props: { tone: 'muted-soft', size: 'md', class: 'lede' }, slots: { default: '<bb-fit mode="block">Lede</bb-fit>' } },

  { name: 'lead-default', template: 'lead', component: Lead, slots: { default: 'Lead' } },
  { name: 'lead-div', template: 'lead', component: Lead, props: { as: 'div', class: 'x' }, slots: { default: 'Lead' } },

  { name: 'cluster-center', template: 'cluster', component: Cluster, props: { justify: 'center' }, slots: { default: '<span>a</span>' } },
  { name: 'cluster-gap', template: 'cluster', component: Cluster, props: { gap: 4, justify: 'between', align: 'baseline', nowrap: true, class: 'x' }, slots: { default: '<span>a</span>' } },

  { name: 'icon-clock', template: 'icon', component: Icon, props: { name: 'clock', size: 11 } },
  { name: 'icon-twitch-styled', template: 'icon', component: Icon, props: { name: 'twitch', size: 14, class: 'bb-text-link__icon', strokeWidth: 2, fill: 'currentColor' } },
  shell('Icon', 'icon'),

  { name: 'mark-default', template: 'mark', component: Mark, props: { class: 'mod__mark' } },
  { name: 'mark-variant-size', template: 'mark', component: Mark, props: { variant: 'dash', size: '8px', style: 'color: red;' } },

  { name: 'glide-default', template: 'glide', component: Glide },
  { name: 'glide-shown', template: 'glide', component: Glide, props: { shown: true, class: 'mods__glide' } },

  { name: 'empty-state-title', template: 'empty_state', component: EmptyState, props: { title: 'No commands' } },
  { name: 'empty-state-full', template: 'empty_state', component: EmptyState, props: { title: 'None', body: 'Try later', class: 'x' }, slots: { default: '<a href="/">Back</a>' } },

  { name: 'visually-hidden', template: 'visually_hidden', component: VisuallyHidden, slots: { default: 'Cooldown 5 seconds' } },
  { name: 'visually-hidden-focusable', template: 'visually_hidden', component: VisuallyHidden, props: { focusable: true, class: 'x' }, attrs: { id: 'skip' }, slots: { default: 'Skip' } },

  { name: 'reading-progress', template: 'reading_progress', component: ReadingProgress },
  { name: 'cursor', template: 'cursor', component: Cursor },

  { name: 'nav-link-rail', template: 'nav_link', component: NavLink, props: { href: '/a', label: 'Alpha', current: true, fit: true } },
  { name: 'nav-link-twitch-external', template: 'nav_link', component: NavLink, props: { href: 'https://x.example.test', label: 'Twitch', variant: 'twitch', external: true, block: true, fit: true, fitGroup: 'g', class: 'x' } },
  { name: 'nav-link-disabled', template: 'nav_link', component: NavLink, props: { label: 'Soon', disabled: true, hint: 'Later' } },

  {
    name: 'bolota-plated',
    template: 'bolota_slot',
    component: Bolota,
    bolota: true,
    props: { name: 'oven_mitt', size: 40 },
    go: { name: 'oven_mitt', size: 40 },
  },
  {
    name: 'bolota-bare-live',
    template: 'bolota_slot',
    component: Bolota,
    bolota: true,
    props: { name: 'oven_fresh', size: 104, palette: GREEN, motionState: 'idle', active: true, gate: true, plate: false },
    go: { name: 'oven_fresh', size: 104, palette: 'green', motion: 'idle', active: true, gate: true, bare: true },
  },
  {
    name: 'bolota-tan-follow-expression',
    template: 'bolota_slot',
    component: Bolota,
    bolota: true,
    props: { name: 'caramel_cass', size: 84, palette: TAN, motionState: 'idle', follow: true, expression: 'excited', active: true, gate: true, title: 'Caramel', class: 'seat__bolota' },
    go: { name: 'caramel_cass', size: 84, palette: 'tan', motion: 'idle', follow: true, expression: 'excited', active: true, gate: true, title: 'Caramel', class: 'seat__bolota' },
  },

  shell('Brand', 'brand'),
  shell('BrandWordmark', 'brand'),
  shell('Hamburger', 'hamburger'),
  shell('LanguageSwitcher', 'language_switcher'),
  shell('LanguageSwitcherForm', 'language_switcher'),
  shell('SocialRail', 'social_rail'),
  shell('MobileMenu', 'mobile_menu'),
  shell('Nav', 'nav', { localeLabel: 'Language' }),
  shell('Footer', 'footer'),
];

export const GENERATED_TEMPLATES = ['studio_scene'];

export const PARTIAL_TEMPLATES = [
  'nav_link_label',
  'brand_body',
  'language_switcher_body',
  'language_switcher_row',
  'language_switcher_flag',
];
