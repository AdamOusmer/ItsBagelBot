// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { SITE_LOGO } from './site-logo';
import type { IconName } from '@bagel/ui/lib/icons';
import type { NavChild, NavGroupDef, NavLink } from './types';
import type { MessageKey } from './i18n/keys';
import { identity, navGroups, navItems, resolveSection, type SectionDef } from './nav-core';

export const GRANTABLE_SECTIONS = ['commands', 'modules', 'channelpoints', 'billing'] as const;
export type GrantSection = (typeof GRANTABLE_SECTIONS)[number];

export type SectionId = 'overview' | 'commands' | 'flows' | 'modules' | 'songqueue' | 'voice' | 'overlays' | 'billing' | 'settings';

export interface DashboardSectionDef extends SectionDef {
  id: SectionId;
  labelKey:
    | 'nav.overview'
    | 'nav.commands'
    | 'nav.flows'
    | 'nav.modules'
    | 'nav.songqueue'
    | 'nav.voice'
    | 'nav.overlays'
    | 'nav.billing'
    | 'nav.settings';
  icon: IconName;
  href: string;
  match: readonly string[];
  ownerOnly?: boolean;
  grant?: GrantSection;
  /** Visible when any of these existing delegation grants opens the page. */
  grantsAny?: readonly GrantSection[];
  offline?: boolean;
  beta?: 'open' | 'premium';
}

export const DASHBOARD_SECTIONS: readonly DashboardSectionDef[] = [
  {
    id: 'overview',
    labelKey: 'nav.overview',
    icon: 'overview',
    href: '/',
    match: ['/'],
    ownerOnly: true
  },
  {
    id: 'commands',
    labelKey: 'nav.commands',
    icon: 'commands',
    href: '/commands',
    match: ['/commands'],
    grant: 'commands'
  },
  {
    id: 'flows',
    labelKey: 'nav.flows',
    icon: 'branch',
    href: '/flows',
    match: ['/flows'],
    ownerOnly: true,
    beta: 'premium'
  },
  {
    id: 'modules',
    labelKey: 'nav.modules',
    icon: 'modules',
    href: '/modules',
    match: ['/modules', '/counters', '/quotes', '/govee', '/channelpoints', '/timers', '/loyalty', '/giveaways', '/playqueue'],
    grant: 'modules'
  },
  {
    id: 'songqueue',
    labelKey: 'nav.songqueue',
    icon: 'music',
    href: '/songqueue',
    match: ['/songqueue'],
    grantsAny: ['modules', 'channelpoints']
  },
  {
    id: 'voice',
    labelKey: 'nav.voice',
    icon: 'waveform',
    href: '/voice',
    match: ['/voice'],
    beta: 'premium',
    ownerOnly: true
  },
  {
    id: 'overlays',
    labelKey: 'nav.overlays',
    icon: 'overlay',
    href: '/overlays/hub',
    match: ['/overlays'],
    beta: 'open',
    ownerOnly: true
  },
  {
    id: 'billing',
    labelKey: 'nav.billing',
    icon: 'card',
    href: '/billing',
    match: ['/billing'],
    grant: 'billing'
  },
  {
    id: 'settings',
    labelKey: 'nav.settings',
    icon: 'settings',
    href: '/settings',
    match: ['/settings', '/access'],
    ownerOnly: true
  }
];

export function sectionForPath(path: string): SectionId {
  return resolveSection(DASHBOARD_SECTIONS, path, 'overview');
}

type NavOpts = {
  isDelegate: boolean;
  sections: readonly string[];
  section: SectionId;
  t?: (key: MessageKey) => string;
  location?: string;
  moduleLinks: readonly NavChild[];
  overlayLinks?: readonly NavChild[];
};

function sectionVisible(def: DashboardSectionDef, opts: NavOpts): boolean {
  if (def.offline) return false;
  if (!opts.isDelegate) return true;
  if (def.ownerOnly) return false;
  if (def.grantsAny) return def.grantsAny.some(grant => opts.sections.includes(grant));
  return !def.grant || opts.sections.includes(def.grant);
}

export function dashboardNavItems(opts: NavOpts): NavLink[] {
  const { section, location } = opts;
  const children: Partial<Record<SectionId, readonly NavChild[]>> = {
    modules: opts.moduleLinks,
    overlays: opts.overlayLinks
  };
  const t = opts.t ?? identity;
  return navItems({
    badge: ({ beta }) => {
      if (!beta) return;
      const logo = beta === 'premium' ? { src: SITE_LOGO.premium, alt: t('billing.premiumOnly') } : undefined;
      return { label: t('nav.beta'), logo };
    },
    sections: DASHBOARD_SECTIONS,
    visible: (def) => sectionVisible(def, opts),
    current: (def) => section === def.id,
    children: ({ id }) => children[id]?.map(link =>
      location === link.href || location?.startsWith(link.href + '/') ? { ...link, current: true } : link
    ),
    t
  });
}

const shortcuts = new Set(['/', '/commands', '/modules', '/billing']);

export function dashboardDockItems(items: readonly NavLink[]): NavLink[] {
  return [...items].sort((a, b) => Number(shortcuts.has(b.href)) - Number(shortcuts.has(a.href)));
}

export function dashboardNavGroups(
  items: readonly NavLink[],
  t: (key: MessageKey) => string = identity
): NavGroupDef[] {
  return navGroups(t('nav.manage'), items);
}
